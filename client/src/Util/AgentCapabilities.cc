#include <Util/AgentCapabilities.hpp>

#include <global.hpp>
#include <Mugen/Service.hpp>

namespace MugenNamespace::Util
{
    static QStringList parseCapabilitiesWire( const QString& wire )
    {
        if ( wire.trimmed().isEmpty() )
            return {};

        QStringList out;
        for ( const auto& part : wire.split( QLatin1Char( ',' ), Qt::SkipEmptyParts ) )
        {
            const auto token = part.trimmed();
            if ( ! token.isEmpty() )
                out.append( token );
        }
        return out;
    }

    static QStringList inferCapabilitiesFromMagic( u64 magicValue )
    {
        if ( magicValue == TenguMagicValue )
        {
            return {
                QString::fromUtf8( AgentCap::Console ),
                QString::fromUtf8( AgentCap::ProcessList ),
                QString::fromUtf8( AgentCap::FileBrowser ),
                QString::fromUtf8( AgentCap::Networking ),
                QString::fromUtf8( AgentCap::BOF ),
            };
        }
        if ( magicValue == DemonMagicValue )
        {
            return {
                QString::fromUtf8( AgentCap::Console ),
                QString::fromUtf8( AgentCap::ProcessList ),
                QString::fromUtf8( AgentCap::FileBrowser ),
                QString::fromUtf8( AgentCap::Networking ),
                QString::fromUtf8( AgentCap::BOF ),
                QString::fromUtf8( AgentCap::ExitThreadProcess ),
            };
        }
        return { QString::fromUtf8( AgentCap::Console ) };
    }

    SessionProtocolCompat CheckSessionProtocolVersion( const QString& wire )
    {
        const auto trimmed = wire.trimmed();
        if ( trimmed.isEmpty() )
            return SessionProtocolCompat::Legacy;

        const auto supported = QString::fromUtf8( SupportedSessionProtocolVersion );
        if ( trimmed == supported )
            return SessionProtocolCompat::Supported;

        bool okAgent = false;
        bool okClient = false;
        const int agentVer = trimmed.toInt( &okAgent );
        const int clientVer = QString::fromUtf8( SupportedSessionProtocolVersion ).toInt( &okClient );
        if ( ! okAgent || ! okClient )
            return SessionProtocolCompat::Invalid;

        if ( agentVer == clientVer || agentVer < clientVer )
            return SessionProtocolCompat::Supported;
        return SessionProtocolCompat::NewerThanClient;
    }

    void ApplySessionCapabilities( SessionItem& session,
                                   const QString& agentKindWire,
                                   const QString& capabilitiesWire )
    {
        session.AgentKind = agentKindWire.trimmed().toLower();
        session.CapabilitiesWire = capabilitiesWire.trimmed();
        session.Capabilities = parseCapabilitiesWire( session.CapabilitiesWire );
        if ( session.Capabilities.isEmpty() )
            session.Capabilities = inferCapabilitiesFromMagic( session.MagicValue );

        if ( session.AgentKind.isEmpty() )
        {
            if ( session.MagicValue == TenguMagicValue )
                session.AgentKind = QStringLiteral( "tengu" );
            else if ( session.MagicValue == DemonMagicValue )
                session.AgentKind = QStringLiteral( "demon" );
            else
                session.AgentKind = QStringLiteral( "external" );
        }
    }

    QStringList CapabilitiesForSession( const SessionItem& session )
    {
        if ( ! session.Capabilities.isEmpty() )
            return session.Capabilities;
        return inferCapabilitiesFromMagic( session.MagicValue );
    }

    bool SessionHasCapability( const SessionItem& session, const char* capability )
    {
        if ( capability == nullptr || *capability == '\0' )
            return false;
        const auto want = QString::fromUtf8( capability );
        for ( const auto& cap : CapabilitiesForSession( session ) )
        {
            if ( cap.compare( want, Qt::CaseInsensitive ) == 0 )
                return true;
        }
        return false;
    }

    bool ContextMenuMatchesAgent( const SessionItem& session, const QString& agentFilter )
    {
        if ( agentFilter.isEmpty() )
            return true;

        const auto kind = SessionDisplayKind( session );
        if ( agentFilter.compare( QStringLiteral( "Tengu" ), Qt::CaseInsensitive ) == 0 )
            return kind.compare( QStringLiteral( "tengu" ), Qt::CaseInsensitive ) == 0;
        if ( agentFilter.compare( QStringLiteral( "Demon" ), Qt::CaseInsensitive ) == 0 )
            return kind.compare( QStringLiteral( "demon" ), Qt::CaseInsensitive ) == 0;
        return kind.compare( agentFilter, Qt::CaseInsensitive ) == 0;
    }

    QString SessionDisplayKind( const SessionItem& session )
    {
        if ( ! session.AgentKind.isEmpty() )
            return session.AgentKind;

        if ( session.MagicValue == TenguMagicValue )
            return QStringLiteral( "tengu" );
        if ( session.MagicValue == DemonMagicValue )
            return QStringLiteral( "demon" );
        return QStringLiteral( "external" );
    }
}