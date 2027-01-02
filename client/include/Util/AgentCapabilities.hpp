#ifndef MUGEN_UTIL_AGENT_CAPABILITIES_HPP
#define MUGEN_UTIL_AGENT_CAPABILITIES_HPP

#include <QString>
#include <QStringList>

#include <global.hpp>

namespace MugenNamespace::Util
{
    // Keep in sync with teamserver/pkg/agent/capabilities.go ProtocolVersion.
    inline constexpr const char* SupportedSessionProtocolVersion = "1";

    enum class SessionProtocolCompat
    {
        Legacy,
        Supported,
        NewerThanClient,
        Invalid,
    };

    namespace AgentCap
    {
        inline constexpr const char* Console           = "console";
        inline constexpr const char* ProcessList       = "process_list";
        inline constexpr const char* FileBrowser       = "file_browser";
        inline constexpr const char* Networking      = "networking";
        inline constexpr const char* BOF               = "bof";
        inline constexpr const char* ExitThreadProcess = "exit_thread_process";
    }

    void ApplySessionCapabilities( SessionItem& session,
                                   const QString& agentKindWire,
                                   const QString& capabilitiesWire );

    SessionProtocolCompat CheckSessionProtocolVersion( const QString& wire );

    QStringList CapabilitiesForSession( const SessionItem& session );
    bool SessionHasCapability( const SessionItem& session, const char* capability );
    bool ContextMenuMatchesAgent( const SessionItem& session, const QString& agentFilter );
    QString SessionDisplayKind( const SessionItem& session );
}

#endif