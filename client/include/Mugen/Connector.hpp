#ifndef MUGEN_CONNECTOR_HPP
#define MUGEN_CONNECTOR_HPP

#include <global.hpp>
#include <QJsonDocument>
#include <QJsonObject>
#include <QWebSocket>
#include <QAbstractSocket>
#include <QTimer>

#include <Mugen/Packager.hpp>

namespace MugenNamespace
{
    class Connector : public QTcpSocket
    {
    private:
        QWebSocket*           Socket     = nullptr;
        Util::ConnectionInfo* Teamserver = nullptr;
        MugenSpace::Packager* Packager   = nullptr;
        QTimer*                 Heartbeat  = nullptr;

        QByteArray OperatorKEXPrivateKey;
        QByteArray OperatorSessionKey;
        uint64_t   OperatorSendSeq    = 0;
        uint64_t   OperatorRecvSeq    = 0;
        bool       OperatorWSAEADActive = false;

        void handleBinaryMessage( const QByteArray& Message );
        void startHeartbeat();
        QByteArray openOperatorMessage( const QByteArray& message ) const;
        QByteArray sealOperatorMessage( const QByteArray& plain ) const;

    public:
        QString ErrorString = nullptr;

        Connector( Util::ConnectionInfo* );
        ~Connector() noexcept;

        bool Disconnect();

        void SendLogin();
        void SendPackage( Util::Packager::PPackage package );
        void activateOperatorKEXFromLogin( const Util::Packager::PPackage& package );
    };
}

#endif //MUGEN_CONNECTOR_HPP
