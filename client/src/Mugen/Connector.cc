#include <Mugen/Connector.hpp>
#include <Mugen/Mugen.hpp>
#include <Mugen/Version.hpp>
#include <Util/operator_kex.hpp>
#include <Util/operator_ws_aead.h>
#include <UserInterface/Widgets/TeamserverTabSession.h>
#include <UserInterface/SmallWidgets/EventViewer.hpp>
#include <QCryptographicHash>
#include <QMap>
#include <QBuffer>
#include <QJsonDocument>
#include <QJsonObject>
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

QByteArray Connector::openOperatorMessage( const QByteArray& message ) const
{
    if ( !OperatorWSAEADActive || OperatorSessionKey.size() != 32 )
        return message;

    const auto doc = QJsonDocument::fromJson( message );
    if ( !doc.isObject() || !doc.object().contains( "Enc" ) )
        return message;

    const QByteArray frame = QByteArray::fromBase64( doc.object().value( "Enc" ).toString().toLatin1() );
    uint8_t*     plain     = nullptr;
    size_t       plainLen  = 0;
    uint64_t     recvSeq   = OperatorRecvSeq;
    if ( operator_ws_open( reinterpret_cast<const uint8_t*>( OperatorSessionKey.constData() ),
                           &recvSeq,
                           reinterpret_cast<const uint8_t*>( frame.constData() ),
                           static_cast<size_t>( frame.size() ),
                           &plain,
                           &plainLen ) != 0 ) {
        return {};
    }
    const QByteArray out = QByteArray( reinterpret_cast<const char*>( plain ), static_cast<int>( plainLen ) );
    free( plain );
    const_cast<Connector*>( this )->OperatorRecvSeq = recvSeq;
    return out;
}

QByteArray Connector::sealOperatorMessage( const QByteArray& plain ) const
{
    if ( !OperatorWSAEADActive || OperatorSessionKey.size() != 32 )
        return plain;

    uint8_t* frame    = nullptr;
    size_t   frameLen = 0;
    uint64_t sendSeq  = OperatorSendSeq;
    if ( operator_ws_seal( reinterpret_cast<const uint8_t*>( OperatorSessionKey.constData() ),
                           &sendSeq,
                           reinterpret_cast<const uint8_t*>( plain.constData() ),
                           static_cast<size_t>( plain.size() ),
                           &frame,
                           &frameLen ) != 0 ) {
        return {};
    }
    const QByteArray wrapped = QByteArray( reinterpret_cast<const char*>( frame ), static_cast<int>( frameLen ) );
    free( frame );
    const_cast<Connector*>( this )->OperatorSendSeq = sendSeq;

    QJsonObject env;
    env.insert( "Enc", QString::fromLatin1( wrapped.toBase64() ) );
    return QJsonDocument( env ).toJson( QJsonDocument::Compact );
}

void Connector::activateOperatorKEXFromLogin( const Util::Packager::PPackage& package )
{
    const auto it = package->Body.Info.find( "OperatorKEXServerPub" );
    if ( it == package->Body.Info.end() || it.value().empty() )
        return;
    if ( OperatorKEXPrivateKey.size() != 32 )
        return;

    const QByteArray serverPub = QByteArray::fromHex( QString::fromStdString( it.value() ).toLatin1() );
    OperatorSessionKey         = ::Util::operatorSessionKey( OperatorKEXPrivateKey, serverPub );
    if ( OperatorSessionKey.size() != 32 )
        return;
    OperatorWSAEADActive = true;
    OperatorSendSeq      = 0;
    OperatorRecvSeq      = 0;
}

void Connector::handleBinaryMessage( const QByteArray& Message )
{
    try {
        const QByteArray payload = openOperatorMessage( Message );
        if ( payload.isEmpty() && OperatorWSAEADActive && Message.contains( "\"Enc\"" ) ) {
            spdlog::warn( "Operator WS decrypt failed" );
            return;
        }
        auto Package = MugenSpace::Packager::DecodePackage( payload.isEmpty() ? Message : payload );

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

    OperatorKEXPrivateKey = ::Util::operatorKEXGeneratePrivateKey();
    const QByteArray clientPub = ::Util::operatorKEXPublicKey( OperatorKEXPrivateKey );
    if ( clientPub.size() == 32 )
        Body.Info[ "OperatorKEXClientPub" ] = clientPub.toHex().toStdString();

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

    QByteArray wire = Packager->EncodePackage( *Package ).toJson( QJsonDocument::Compact );
    const bool cleartextLogin = Package->Head.Event == Util::Packager::InitConnection::Type
        && Package->Body.SubEvent == Util::Packager::InitConnection::Login;
    if ( OperatorWSAEADActive && !cleartextLogin )
        wire = sealOperatorMessage( wire );
    Socket->sendBinaryMessage( wire );
}