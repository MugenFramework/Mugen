#include <Util/CoreOperatorCommands.hpp>

namespace MugenNamespace::Util::CoreOperatorCommands
{
    static bool inSet( const QString& cmd, const QStringList& set )
    {
        for ( const auto& entry : set )
        {
            if ( cmd.compare( entry, Qt::CaseInsensitive ) == 0 )
                return true;
        }
        return false;
    }

    // Cross-agent operator vocabulary (v1). Names differ by OS where noted in docs.
    static QStringList demonCore()
    {
        return {
            QStringLiteral( "sleep" ),
            QStringLiteral( "checkin" ),
            QStringLiteral( "exit" ),
            QStringLiteral( "whoami" ),
            QStringLiteral( "shell" ),
            QStringLiteral( "ps" ),
            QStringLiteral( "pwd" ),
            QStringLiteral( "cd" ),
            QStringLiteral( "dir" ),
            QStringLiteral( "cat" ),
            QStringLiteral( "download" ),
            QStringLiteral( "upload" ),
            QStringLiteral( "mkdir" ),
            QStringLiteral( "remove" ),
            QStringLiteral( "cp" ),
            QStringLiteral( "mv" ),
            QStringLiteral( "job" ),
            QStringLiteral( "task" ),
            QStringLiteral( "proc" ),
        };
    }

    static QStringList tenguCore()
    {
        return {
            QStringLiteral( "sleep" ),
            QStringLiteral( "exit" ),
            QStringLiteral( "whoami" ),
            QStringLiteral( "shell" ),
            QStringLiteral( "ps" ),
            QStringLiteral( "pwd" ),
            QStringLiteral( "cd" ),
            QStringLiteral( "ls" ),
            QStringLiteral( "cat" ),
            QStringLiteral( "download" ),
            QStringLiteral( "upload" ),
            QStringLiteral( "mkdir" ),
            QStringLiteral( "rm" ),
            QStringLiteral( "cp" ),
            QStringLiteral( "kill" ),
            QStringLiteral( "task" ),
        };
    }

    static QStringList demonNetworking()
    {
        return {
            QStringLiteral( "pivot" ),
            QStringLiteral( "rportfwd" ),
            QStringLiteral( "socks" ),
        };
    }

    static QStringList tenguNetworking()
    {
        return {
            QStringLiteral( "rportfwd" ),
            QStringLiteral( "pivot" ),
            QStringLiteral( "socks5" ),
        };
    }

    QStringList sharedCoreSummaryNames()
    {
        QStringList out;
        for ( const auto& name : tenguCore() )
        {
            if ( demonCore().contains( name, Qt::CaseInsensitive ) )
                out.append( name );
        }
        return out;
    }

    bool isCoreCommand( AgentConsole agent, const QString& topLevelCommand )
    {
        switch ( agent )
        {
        case AgentConsole::Demon:
            return inSet( topLevelCommand, demonCore() );
        case AgentConsole::Tengu:
            return inSet( topLevelCommand, tenguCore() );
        }
        return false;
    }

    bool isNetworkingCommand( AgentConsole agent, const QString& topLevelCommand )
    {
        if ( topLevelCommand.startsWith( QStringLiteral( "pivot" ), Qt::CaseInsensitive )
             || topLevelCommand.startsWith( QStringLiteral( "socks" ), Qt::CaseInsensitive ) )
        {
            return true;
        }
        switch ( agent )
        {
        case AgentConsole::Demon:
            return inSet( topLevelCommand, demonNetworking() );
        case AgentConsole::Tengu:
            return inSet( topLevelCommand, tenguNetworking() );
        }
        return false;
    }

    QVector<HelpRow> tenguHelpCore()
    {
        return {
            { QStringLiteral( "sleep" ), QStringLiteral( "Command" ), QStringLiteral( "set sleep delay and jitter" ) },
            { QStringLiteral( "exit" ), QStringLiteral( "Command" ), QStringLiteral( "terminate the agent" ) },
            { QStringLiteral( "whoami" ), QStringLiteral( "Command" ), QStringLiteral( "identity, groups, caps (session sync)" ) },
            { QStringLiteral( "shell" ), QStringLiteral( "Command" ), QStringLiteral( "run command on PTY (120s cap)" ) },
            { QStringLiteral( "ps" ), QStringLiteral( "Command" ), QStringLiteral( "list processes" ) },
            { QStringLiteral( "pwd" ), QStringLiteral( "Command" ), QStringLiteral( "print working directory" ) },
            { QStringLiteral( "cd" ), QStringLiteral( "Command" ), QStringLiteral( "change working directory" ) },
            { QStringLiteral( "ls" ), QStringLiteral( "Command" ), QStringLiteral( "list directory (Demon: dir)" ) },
            { QStringLiteral( "cat" ), QStringLiteral( "Command" ), QStringLiteral( "display file contents" ) },
            { QStringLiteral( "download" ), QStringLiteral( "Command" ), QStringLiteral( "download file from target" ) },
            { QStringLiteral( "upload" ), QStringLiteral( "Command" ), QStringLiteral( "upload file to target" ) },
            { QStringLiteral( "mkdir" ), QStringLiteral( "Command" ), QStringLiteral( "create directory (recursive)" ) },
            { QStringLiteral( "rm" ), QStringLiteral( "Command" ), QStringLiteral( "remove file or dir (Demon: remove)" ) },
            { QStringLiteral( "cp" ), QStringLiteral( "Command" ), QStringLiteral( "copy file" ) },
            { QStringLiteral( "kill" ), QStringLiteral( "Command" ), QStringLiteral( "kill process by PID (Demon: proc kill)" ) },
            { QStringLiteral( "task" ), QStringLiteral( "Module" ), QStringLiteral( "task manager (list/clear)" ) },
            { QStringLiteral( "help" ), QStringLiteral( "Command" ), QStringLiteral( "show this help" ) },
            { QStringLiteral( "info" ), QStringLiteral( "Command" ), QStringLiteral( "session metadata (client-only)" ) },
        };
    }

    QVector<HelpRow> tenguHelpPlatform()
    {
        return {
            { QStringLiteral( "pty" ), QStringLiteral( "Command" ), QStringLiteral( "interactive PTY (start | send | stop)" ) },
            { QStringLiteral( "id" ), QStringLiteral( "Command" ), QStringLiteral( "uid/gid identity (lightweight)" ) },
            { QStringLiteral( "env" ), QStringLiteral( "Command" ), QStringLiteral( "environment variables" ) },
            { QStringLiteral( "chmod" ), QStringLiteral( "Command" ), QStringLiteral( "change file permissions" ) },
            { QStringLiteral( "bof" ), QStringLiteral( "Command" ), QStringLiteral( "ELF BOF (alias: inline-execute)" ) },
            { QStringLiteral( "inline-execute" ), QStringLiteral( "Command" ), QStringLiteral( "ELF BOF in child process" ) },
            { QStringLiteral( "ssh-jump" ), QStringLiteral( "Command" ), QStringLiteral( "lateral via SSH (jump ssh)" ) },
            { QStringLiteral( "persist" ), QStringLiteral( "Command" ), QStringLiteral( "cron | systemd | bash (implant); prefer module helpers for new persist" ) },
            { QStringLiteral( "memfd" ), QStringLiteral( "Command" ), QStringLiteral( "run ELF via memfd_create" ) },
            { QStringLiteral( "screenshot" ), QStringLiteral( "Command" ), QStringLiteral( "capture screen (scrot/grim)" ) },
            { QStringLiteral( "arp" ), QStringLiteral( "Module-candidate" ), QStringLiteral( "ARP table → prefer tengu/situational-awareness" ) },
            { QStringLiteral( "netstat" ), QStringLiteral( "Module-candidate" ), QStringLiteral( "sockets → prefer module pack" ) },
            { QStringLiteral( "route" ), QStringLiteral( "Module-candidate" ), QStringLiteral( "routing table → prefer module pack" ) },
            { QStringLiteral( "ifconfig" ), QStringLiteral( "Module-candidate" ), QStringLiteral( "interfaces → prefer module pack" ) },
            { QStringLiteral( "portscan" ), QStringLiteral( "Module-candidate" ), QStringLiteral( "TCP scan (forked) → module long-term" ) },
            { QStringLiteral( "privesc" ), QStringLiteral( "Module-candidate" ), QStringLiteral( "recon → module / whoami all" ) },
            { QStringLiteral( "harvest" ), QStringLiteral( "Module-candidate" ), QStringLiteral( "cred harvest → module pack" ) },
            { QStringLiteral( "keylog" ), QStringLiteral( "Module-candidate" ), QStringLiteral( "keystrokes → module long-term" ) },
            { QStringLiteral( "procdump" ), QStringLiteral( "Module-candidate" ), QStringLiteral( "memory scan → module long-term" ) },
        };
    }

    QVector<HelpRow> tenguHelpNetworking()
    {
        return {
            { QStringLiteral( "rportfwd" ), QStringLiteral( "Module" ), QStringLiteral( "reverse port forward (add/rm/list)" ) },
            { QStringLiteral( "pivot tcp" ), QStringLiteral( "Module" ), QStringLiteral( "TCP pivot listen | disconnect" ) },
            { QStringLiteral( "socks5" ), QStringLiteral( "Module" ), QStringLiteral( "SOCKS5 proxy (start/stop)" ) },
        };
    }
}