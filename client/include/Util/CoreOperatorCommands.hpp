#ifndef MUGEN_UTIL_CORE_OPERATOR_COMMANDS_HPP
#define MUGEN_UTIL_CORE_OPERATOR_COMMANDS_HPP

#include <QString>
#include <QStringList>
#include <QVector>

namespace MugenNamespace::Util::CoreOperatorCommands
{
    enum class AgentConsole { Demon, Tengu };

    struct HelpRow
    {
        QString name;
        QString kind;
        QString description;
    };

    QStringList sharedCoreSummaryNames();

    bool isCoreCommand( AgentConsole agent, const QString& topLevelCommand );
    bool isNetworkingCommand( AgentConsole agent, const QString& topLevelCommand );

    QVector<HelpRow> tenguHelpCore();
    QVector<HelpRow> tenguHelpPlatform();
    QVector<HelpRow> tenguHelpNetworking();
}

#endif