#include <Mugen/Connector.hpp>
#include <Mugen/Mugen.hpp>
#include <Mugen/Version.hpp>
#include <UserInterface/Widgets/TeamserverTabSession.h>
#include <UserInterface/SmallWidgets/EventViewer.hpp>
#include <QCryptographicHash>
#include <QMap>
#include <QBuffer>
#include <exception>

namespace {
// Many reverse proxies idle-timeout near 60s; ping more often than that.
constexpr int kHeartbeatIntervalMs = 45 * 1000;
}

Connector::Connector( Util::ConnectionInfo* ConnectionInfo )
{
    Teamserver   = ConnectionInfo;
    Socket       = new QWebSocket();
    Packager     = new MugenSpace::Packager;
    Packager->setTeamserver( Teamserver->Name );
    Heartbeat    = new QTimer( this );

    auto Server  = "wss://" + Teamserver->Host + ":" + this->Teamserver->Port + "/mugen/";
    auto SslConf = Socket->sslConfiguration();

    Socket->setSslConfiguration( SslConf );

    QObject::connect( Heartbeat, &QTimer::timeout, this, [this]() {
        if ( Socket && Socket->state() == QAbstractSocket::ConnectedState )
            Socket->ping( QByteArray( "mugen" ) );
    } );

    QObject::connect( Socket, QOverload<const QList<QSslError>&>::of( &QWebSocket::sslErrors ),
                      this, [&]( const QList<QSslError>& errors ) {
        for ( auto& err : errors ) {
            auto cert = err.certificate();
            if ( !cert.isNull() ) {
                auto raw = cert.digest( QCryptographicHash::Sha256 );
                QStringList parts;
                for ( auto b : raw )
                    parts << QString( "%1" ).arg( static_cast<quint8>( b ), 2, 16, QChar( '0' ) ).toUpper();
                MugenX::Teamserver.TLSFingerprint = parts.join( ":" );
                break;
            }
        }
        Socket->ignoreSslErrors();
    } );

    QObject::connect( Socket, &QWebSocket::binaryMessageReceived, this, [this]( const QByteArray& Message ) {
        handleBinaryMessage( Message );
    } );

    QObject::connect( Socket, &QWebSocket::connected, this, [this]() {
        try {
            if ( MugenX::Teamserver.TLSFingerprint.isEmpty() ) {
                auto cert = Socket->sslConfiguration().peerCertificate();
                if ( !cert.isNull() ) {
                    auto raw = cert.digest( QCryptographicHash::Sha256 );
                    QStringList parts;
                    for ( auto b : raw )
                        parts << QString( "%1" ).arg( static_cast<quint8>( b ), 2, 16, QChar( '0' ) ).toUpper();
                    MugenX::Teamserver.TLSFingerprint = parts.join( ":" );
                }
            }

            startHeartbeat();
            SendLogin();
        } catch ( const std::exception& ex ) {
            spdlog::error( "WebSocket connected handler: {}", ex.what() );
        } catch ( ... ) {
            spdlog::error( "WebSocket connected handler: unknown exception" );
        }
    } );

    QObject::connect( Socket, &QWebSocket::disconnected, this, [this]() {
        if ( Heartbeat )
            Heartbeat->stop();

        MessageBox( "Teamserver error", Socket->errorString(), QMessageBox::Critical );

        Socket->close();

        Mugen::Exit();
    } );

    Socket->open( QUrl( Server ) );
}

void Connector::handleBinaryMessage( const QByteArray& Message )
{
    try {
        auto Package = MugenSpace::Packager::DecodePackage( Message );

        if ( Package == nullptr ) {
            spdlog::warn( "Ignored invalid teamserver package ({} bytes)", Message.size() );
            return;
        }

        if ( !Packager ) {
            delete Package;
            spdlog::warn( "Dropping package: packager not initialized" );
            return;
        }

        Packager->DispatchPackage( Package );
        delete Package;
    } catch ( const std::exception& ex ) {
        spdlog::error( "WebSocket dispatch: {}", ex.what() );
    } catch ( ... ) {
        spdlog::error( "WebSocket dispatch: unknown exception" );
    }
}

void Connector::startHeartbeat()
{
    if ( !Heartbeat )
        return;

    Heartbeat->setInterval( kHeartbeatIntervalMs );
    if ( !Heartbeat->isActive() )
        Heartbeat->start();
}

bool Connector::Disconnect()
{
    if ( this->Socket != nullptr )
    {
        if ( Heartbeat )
            Heartbeat->stop();
        this->Socket->disconnect();
        return true;
    }

    return false;
}

Connector::~Connector() noexcept
{
    if ( Heartbeat )
        Heartbeat->stop();
    delete Packager;
    delete this->Socket;
}

void Connector::SendLogin()
{
    Util::Packager::Package Package;

    Util::Packager::Head_t Head;
    Util::Packager::Body_t Body;

    Head.Event              = Util::Packager::InitConnection::Type;
    Head.User               = this->Teamserver->User.toStdString();
    Head.Time               = CurrentTime().toStdString();

    Body.SubEvent           = Util::Packager::InitConnection::Login;
    Body.Info[ "User" ]          = this->Teamserver->User.toStdString();
    Body.Info[ "Password" ]      = QCryptographicHash::hash( this->Teamserver->Password.toLocal8Bit(), QCryptographicHash::Sha3_256 ).toHex().toStdString();
    Body.Info[ "ClientVersion" ] = MUGEN_CLIENT_VERSION;
    if ( !MugenX::Teamserver.TLSFingerprint.isEmpty() )
        Body.Info[ "ObservedTeamserverTLS" ] = MugenX::Teamserver.TLSFingerprint.toStdString();

    Package.Head = Head;
    Package.Body = Body;

    SendPackage( &Package );
}

void Connector::SendPackage( Util::Packager::PPackage Package )
{
    if ( !Packager || !Socket || Socket->state() != QAbstractSocket::ConnectedState ) {
        spdlog::warn( "SendPackage skipped: not connected" );
        return;
    }

    Socket->sendBinaryMessage( Packager->EncodePackage( *Package ).toJson( QJsonDocument::Compact ) );
}