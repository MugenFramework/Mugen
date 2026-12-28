#include <global.hpp>

#include <Mugen/Tengu/TenguCmdDispatch.h>
#include <UserInterface/Widgets/DemonInteracted.h>
#include <Util/ColorText.h>
#include <Util/CoreOperatorCommands.hpp>
#include <Mugen/Packager.hpp>

#include <filesystem>

using namespace MugenNamespace::MugenSpace;
using namespace MugenNamespace::UserInterface::Widgets;
using namespace Util;

auto TenguCommands::SetTenguConsole( DemonInteracted* pInteracted ) -> void
{
    TenguConsole = pInteracted;
}

auto TenguCommands::ConsoleInfo( bool Show, QString TaskID, const QString& text ) -> QString
{
    if ( TaskID.isEmpty() )
        TaskID = Util::gen_random( 8 ).c_str();

    if ( ! Show )
    {
        auto msg = ColorText::Cyan( "[*]" ) + " " +
                   ColorText::Comment( "[" + TaskID + "]" ) + " " +
                   ColorText::Cyan( text.toHtmlEscaped() );
        TenguConsole->Console->append( msg );
    }
    return TaskID;
}

auto TenguCommands::ConsoleError( const QString& text ) -> void
{
    TenguConsole->Console->append( "" );
    TenguConsole->Console->append( Prompt );
    TenguConsole->Console->append( ColorText::Red( "[!]" ) + " " + text.toHtmlEscaped() );
}

// SendTask sends the raw command text to the teamserver via the Teamserver CommandID path.
// The server-side TenguTeamserverTaskPrepare then parses and queues the job.
auto TenguCommands::SendTask( const QString& TaskID, const QString& command ) -> void
{
    auto Body = Util::Packager::Body_t {
        .SubEvent = Util::Packager::Session::SendCommand,
        .Info = {
            { "TaskID",      TaskID.toStdString() },
            { "DemonID",     AgentID.toStdString() },
            { "CommandID",   "Teamserver" },
            { "CommandLine", command.toStdString() },
            { "Command",     command.toStdString() },
        },
    };

    NewPackageCommand( Teamserver, Body );
}

// DispatchCommand handles all operator input for Tengu sessions.
// All commands are forwarded as raw text to the teamserver for server-side parsing.
auto TenguCommands::DispatchCommand( bool Send, QString TaskID, const QString& commandline ) -> bool
{
    if ( commandline.isEmpty() )
        return false;

    auto parts = commandline.trimmed().split( " " );
    auto cmd   = parts[0].toLower();

    // Local info display - does not send to agent.
    if ( cmd == "info" )
    {
        for ( const auto& s : MugenX::Teamserver.Sessions )
        {
            if ( s.Name != AgentID )
                continue;

            auto row = []( const QString& key, const QString& val ) -> QString {
                return "  " + ColorText::Cyan( key.leftJustified( 14 ) ) + "  " + val.toHtmlEscaped();
            };

            TenguConsole->Console->append( "" );
            TenguConsole->Console->append( Prompt );
            TenguConsole->Console->append( ColorText::Pink( "Session Info - " + s.Name ) );
            TenguConsole->Console->append( row( "User",      s.User ) );
            TenguConsole->Console->append( row( "Hostname",  s.Computer ) );
            TenguConsole->Console->append( row( "Domain",    s.Domain.isEmpty() ? "-" : s.Domain ) );
            TenguConsole->Console->append( row( "OS",        s.OS + ( s.OSArch.isEmpty() ? "" : " (" + s.OSArch + ")" ) ) );
            TenguConsole->Console->append( row( "Process",   s.Process + " [" + s.PID + "]" ) );
            TenguConsole->Console->append( row( "Arch",      s.Arch ) );
            TenguConsole->Console->append( row( "External",  s.External ) );
            TenguConsole->Console->append( row( "Internal",  s.Internal ) );
            TenguConsole->Console->append( row( "Listener",  s.Listener ) );
            TenguConsole->Console->append( row( "Sleep",     QString::number( s.SleepDelay ) + "s  jitter " + QString::number( s.SleepJitter ) + "%" ) );
            TenguConsole->Console->append( row( "First seen", s.First ) );
            TenguConsole->Console->append( row( "Last seen",  s.Last ) );
            TenguConsole->Console->append( "" );
            return true;
        }
        ConsoleError( "Session not found." );
        return false;
    }

    // Local help display - does not send to agent.
    if ( cmd == "help" )
    {
        auto row = []( const QString& name, const QString& type, const QString& desc ) -> QString {
            return "  " + name.leftJustified( 25 ) + type.leftJustified( 13 ) + desc;
        };

        TenguConsole->Console->append( "" );
        TenguConsole->Console->append( Prompt );
        auto appendRows = [&]( const QString& title, const QVector<CoreOperatorCommands::HelpRow>& rows ) {
            if ( rows.isEmpty() )
                return;
            TenguConsole->Console->append( "" );
            TenguConsole->Console->append( title );
            TenguConsole->Console->append( QString( title.length(), QLatin1Char( '-' ) ) );
            TenguConsole->Console->append( row( "Command", "Type", "Description" ) );
            TenguConsole->Console->append( row( "-------", "-------", "-----------" ) );
            for ( const auto& r : rows )
                TenguConsole->Console->append( row( r.name, r.kind, r.description ) );
        };

        TenguConsole->Console->append( "Tengu help (core + networking + platform + modules)" );
        TenguConsole->Console->append( "Shared with Demon: " + CoreOperatorCommands::sharedCoreSummaryNames().join( ", " ) );
        TenguConsole->Console->append( "Demon-only core today: checkin, dir/remove/mv, proc, job" );

        appendRows( "Core (operator baseline)", CoreOperatorCommands::tenguHelpCore() );
        appendRows( "Networking (capability)", CoreOperatorCommands::tenguHelpNetworking() );
        appendRows( "Platform (Linux implant)", CoreOperatorCommands::tenguHelpPlatform() );

        // Python-registered Tengu commands
        auto hasPython = false;
        for ( auto& PyCmd : MugenX::Teamserver.RegisteredCommands )
        {
            if ( PyCmd.Agent != "Tengu" )
                continue;
            if ( ! hasPython )
            {
                TenguConsole->Console->append( "" );
                TenguConsole->Console->append( "Modules (Python)" );
                TenguConsole->Console->append( "================" );
                TenguConsole->Console->append( "" );
                TenguConsole->Console->append( row( "Command", "Type", "Description" ) );
                TenguConsole->Console->append( row( "-------", "-------", "-----------" ) );
                hasPython = true;
            }
            auto cmdName = PyCmd.Module.empty()
                ? QString( PyCmd.Command.c_str() )
                : QString( PyCmd.Module.c_str() ) + " " + QString( PyCmd.Command.c_str() );
            TenguConsole->Console->append( row( cmdName, "Command", QString( PyCmd.Help.c_str() ) ) );
        }

        TenguConsole->Console->append( "" );
        return true;
    }

    // Check Python-registered Tengu commands before the built-in list.
    for ( auto& PyCmd : MugenX::Teamserver.RegisteredCommands )
    {
        if ( PyCmd.Agent != "Tengu" )
            continue;

        bool match    = false;
        int  argStart = 1;

        if ( ! PyCmd.Module.empty() )
        {
            if ( parts.size() >= 2 &&
                 parts[0].compare( PyCmd.Module.c_str(), Qt::CaseInsensitive ) == 0 &&
                 parts[1].compare( PyCmd.Command.c_str(), Qt::CaseInsensitive ) == 0 )
            {
                match    = true;
                argStart = 2;
            }
        }
        else
        {
            if ( parts[0].compare( PyCmd.Command.c_str(), Qt::CaseInsensitive ) == 0 )
            {
                match    = true;
                argStart = 1;
            }
        }

        if ( ! match )
            continue;

        if ( ! Send )
            return true;

        int       nargs    = parts.size() - argStart + 1;
        PyObject* FuncArgs = PyTuple_New( nargs );

        PyTuple_SetItem( FuncArgs, 0, PyUnicode_FromString( AgentID.toStdString().c_str() ) );
        for ( int i = argStart; i < parts.size(); i++ )
            PyTuple_SetItem( FuncArgs, i - argStart + 1, PyUnicode_FromString( parts[i].toStdString().c_str() ) );

        auto savedPath = std::string();
        if ( ! PyCmd.Path.empty() )
        {
            savedPath = std::filesystem::current_path();
            std::filesystem::current_path( PyCmd.Path );
        }

        PyObject* Return = PyObject_CallObject( (PyObject*) PyCmd.Function, FuncArgs );

        if ( ! savedPath.empty() )
            std::filesystem::current_path( savedPath );

        if ( Return == nullptr && PyErr_Occurred() )
        {
            PyErr_PrintEx( 0 );
            PyErr_Clear();
            ConsoleError( "Python command failed: " + parts[0] );
        }

        Py_CLEAR( FuncArgs );
        Py_XDECREF( Return );
        return true;
    }

    if ( cmd == "havoc" )
    {
        auto art = [&]( const QString& hex, const QString& line ) {
            TenguConsole->Console->append(
                "<span style=\"color:" + hex + ";\">" +
                QString(line).replace( " ", "&nbsp;" ) +
                "</span>"
            );
        };
        TenguConsole->Console->append( "" );
        art( ColorText::Colors::Hex::Purple, "  #   #  ###  #   #  ###   ###  " );
        art( ColorText::Colors::Hex::Purple, "  #   # #   # #   # #   # #     " );
        art( ColorText::Colors::Hex::Purple, "  ##### ##### #   # #   # #     " );
        art( ColorText::Colors::Hex::Purple, "  #   # #   #  # #  #   # #     " );
        art( ColorText::Colors::Hex::Purple, "  #   # #   #   #    ###   ###  " );
        TenguConsole->Console->append( "" );
        TenguConsole->Console->append( ColorText::Comment( "  Mugen is built on the shoulders of giants." ) );
        TenguConsole->Console->append( ColorText::Comment( "  Havoc (GPL-3.0, December 2025) laid the foundation." ) );
        TenguConsole->Console->append( ColorText::Comment( "  No paywalls, no closed doors. The spirit lives on." ) );
        TenguConsole->Console->append( "" );
        return true;
    }

    if ( cmd == "5pider" || cmd == "c5pider" )
    {
        auto art = [&]( const QString& hex, const QString& line ) {
            TenguConsole->Console->append(
                "<span style=\"color:" + hex + ";\">" +
                QString(line).replace( " ", "&nbsp;" ) +
                "</span>"
            );
        };
        TenguConsole->Console->append( "" );
        art( ColorText::Colors::Hex::Pink, "  ###  ###  ###  ###  ###  ###" );
        art( ColorText::Colors::Hex::Pink, "  #    # #   #   # #  #    # #" );
        art( ColorText::Colors::Hex::Pink, "  ###  ###   #   # #  ##   ## " );
        art( ColorText::Colors::Hex::Pink, "    #  #     #   # #  #    # #" );
        art( ColorText::Colors::Hex::Pink, "  ###  #    ###  ###  ###  # #" );
        TenguConsole->Console->append( "" );
        TenguConsole->Console->append( ColorText::Comment( "  @C5pider - architect of Havoc, father of Demon." ) );
        TenguConsole->Console->append( ColorText::Comment( "  His work lives on in every shellcode we execute." ) );
        TenguConsole->Console->append( ColorText::Comment( "  Mugen would not exist without him." ) );
        TenguConsole->Console->append( "" );
        return true;
    }

    // Validate known built-in commands before sending.
    static const QStringList KnownCmds = {
        "info", "shell", "sleep", "exit", "pwd", "ls", "cd", "download", "task",
        "upload", "cat", "mkdir", "rm", "ps", "id", "env", "ifconfig",
        "chmod", "cp", "kill", "socks5", "ssh-jump", "jump", "inline-execute", "bof",
        "netstat", "arp", "route", "persist", "screenshot", "whoami", "keylog",
        "harvest", "memfd", "portscan", "privesc", "procdump", "rportfwd", "pivot"
    };

    if ( ! KnownCmds.contains( cmd ) )
    {
        ConsoleError( "Unknown command: " + cmd + ". Type 'help' for available commands." );
        return false;
    }

    if ( cmd == "shell" && parts.size() < 2 )
    {
        ConsoleError( "Usage: shell <command>" );
        return false;
    }

    if ( cmd == "cd" && parts.size() < 2 )
    {
        ConsoleError( "Usage: cd <path>" );
        return false;
    }

    if ( cmd == "cat" && parts.size() < 2 )
    {
        ConsoleError( "Usage: cat <path>" );
        return false;
    }

    if ( cmd == "mkdir" && parts.size() < 2 )
    {
        ConsoleError( "Usage: mkdir <path>" );
        return false;
    }

    if ( cmd == "rm" && parts.size() < 2 )
    {
        ConsoleError( "Usage: rm [-r] <path>" );
        return false;
    }

    if ( cmd == "cp" && parts.size() < 3 )
    {
        ConsoleError( "Usage: cp <src> <dst>" );
        return false;
    }

    if ( cmd == "chmod" && parts.size() < 3 )
    {
        ConsoleError( "Usage: chmod <octal_mode> <path>" );
        return false;
    }

    if ( cmd == "download" && parts.size() < 2 )
    {
        ConsoleError( "Usage: download <remote_path>" );
        return false;
    }

    if ( cmd == "upload" && parts.size() < 3 )
    {
        ConsoleError( "Usage: upload <local_path> <remote_path>" );
        return false;
    }

    if ( cmd == "kill" && parts.size() < 2 )
    {
        ConsoleError( "Usage: kill <pid>" );
        return false;
    }

    if ( cmd == "pivot" )
    {
        if ( parts.size() < 2 || parts[1] != "tcp" )
        {
            ConsoleError( "Usage: pivot tcp <listen <port>|disconnect <id>>" );
            return false;
        }
        if ( parts.size() < 3 || ( parts[2] != "listen" && parts[2] != "disconnect" ) )
        {
            ConsoleError( "Usage: pivot tcp <listen <port>|disconnect <id>>" );
            return false;
        }
        if ( parts.size() < 4 )
        {
            ConsoleError( parts[2] == "listen" ? "Usage: pivot tcp listen <port>" : "Usage: pivot tcp disconnect <id>" );
            return false;
        }
    }

    if ( cmd == "socks5" && ( parts.size() < 2 || ( parts[1] != "start" && parts[1] != "stop" ) ) )
    {
        ConsoleError( "Usage: socks5 <start [port]|stop>" );
        return false;
    }

    if ( cmd == "task" && ( parts.size() < 2 || ( parts[1] != "list" && parts[1] != "clear" ) ) )
    {
        ConsoleError( "Usage: task <list|clear>" );
        return false;
    }

    if ( ( cmd == "inline-execute" || cmd == "bof" ) && parts.size() < 2 )
    {
        ConsoleError( "Usage: " + cmd + " <path.o> [str:value] [int:123] [short:5] [bin:hexdata]" );
        return false;
    }

    if ( cmd == "persist" )
    {
        if ( parts.size() < 3 )
        {
            ConsoleError( "Usage: persist <cron|systemd|bash> <payload_path> [cron_interval]" );
            return false;
        }
        if ( parts[1] != "cron" && parts[1] != "systemd" && parts[1] != "bash" )
        {
            ConsoleError( "persist: unknown method '" + parts[1] + "'. Use: cron, systemd, bash" );
            return false;
        }
    }

    TaskID = ConsoleInfo( Send, TaskID, "Tengu >> " + commandline );
    CommandInputList[ TaskID ] = commandline;

    if ( Send )
        SendTask( TaskID, commandline );

    return true;
}
