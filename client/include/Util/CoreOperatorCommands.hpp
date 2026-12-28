#ifndef MUGEN_UTIL_CORE_OPERATOR_COMMANDS_HPP
#define MUGEN_UTIL_CORE_OPERATOR_COMMANDS_HPP

#include <QString>
#include <QStringList>

namespace MugenNamespace::Util::CoreOperatorCommands
{
    // Shared operator vocabulary (see docs/architecture/core-operator-commands.md).
    inline QStringList sharedCommandNames()
    {
        return {
            QStringLiteral( "sleep" ),
            QStringLiteral( "checkin" ),
            QStringLiteral( "exit" ),
            QStringLiteral( "shell" ),
            QStringLiteral( "whoami" ),
            QStringLiteral( "ps" ),
        };
    }

    inline bool isSharedCoreCommand( const QString& name )
    {
        return sharedCommandNames().contains( name, Qt::CaseInsensitive );
    }
}

#endif