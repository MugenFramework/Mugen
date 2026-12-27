#ifndef OPERATOR_KEX_HPP
#define OPERATOR_KEX_HPP

#include <QByteArray>

namespace Util {

QByteArray operatorKEXGeneratePrivateKey();
QByteArray operatorKEXPublicKey( const QByteArray& privateKey );
QByteArray operatorSessionKey( const QByteArray& privateKey, const QByteArray& peerPublicKey );

} // namespace Util

#endif