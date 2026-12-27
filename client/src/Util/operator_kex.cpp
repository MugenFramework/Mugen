#include <Util/operator_kex.hpp>

#include <crypt/monocypher.h>

#include <QCryptographicHash>
#include <QMessageAuthenticationCode>
#include <QRandomGenerator>

namespace {

QByteArray hkdfSha256( const QByteArray& sharedSecret )
{
    const QByteArray salt( 32, '\0' );
    const QByteArray info = "mugen-operator-ws-v1";

    const QByteArray prk = QMessageAuthenticationCode::hash( sharedSecret, salt, QCryptographicHash::Sha256 );
    const QByteArray expandInput = info + char( 0x01 );
    return QMessageAuthenticationCode::hash( expandInput, prk, QCryptographicHash::Sha256 );
}

} // namespace

namespace Util {

QByteArray operatorKEXGeneratePrivateKey()
{
    QByteArray sk( 32, '\0' );
    for ( int i = 0; i < 32; ++i )
        sk[ i ] = char( QRandomGenerator::global()->generate() & 0xff );
    auto* raw = reinterpret_cast<uint8_t*>( sk.data() );
    raw[ 0 ] &= 0xf8;
    raw[ 31 ] &= 0x7f;
    raw[ 31 ] |= 0x40;
    return sk;
}

QByteArray operatorKEXPublicKey( const QByteArray& privateKey )
{
    QByteArray pk( 32, '\0' );
    if ( privateKey.size() != 32 )
        return {};
    crypto_x25519_public_key( reinterpret_cast<uint8_t*>( pk.data() ),
                              reinterpret_cast<const uint8_t*>( privateKey.constData() ) );
    return pk;
}

QByteArray operatorSessionKey( const QByteArray& privateKey, const QByteArray& peerPublicKey )
{
    if ( privateKey.size() != 32 || peerPublicKey.size() != 32 )
        return {};
    QByteArray shared( 32, '\0' );
    crypto_x25519( reinterpret_cast<uint8_t*>( shared.data() ),
                   reinterpret_cast<const uint8_t*>( privateKey.constData() ),
                   reinterpret_cast<const uint8_t*>( peerPublicKey.constData() ) );
    return hkdfSha256( shared ).left( 32 );
}

} // namespace Util