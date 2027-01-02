#ifndef MUGEN_MENU_ICONS_HPP
#define MUGEN_MENU_ICONS_HPP

#include <QAction>
#include <QIcon>
#include <QImage>
#include <QPixmap>
#include <QSize>
#include <QString>

namespace MugenNamespace::UserInterface {

inline QString MenuIconPath( const char* name )
{
    return QStringLiteral( ":/icons/menu/" ) + QString::fromUtf8( name ) + QStringLiteral( ".png" );
}

inline void ApplyMenuIcon( QAction* action, const char* name )
{
    if ( action )
        action->setIcon( QIcon( MenuIconPath( name ) ) );
}

/** Dark line art from :/images/MugenLogo → white strokes, no harsh threshold (keeps katana/infinity detail). */
inline QPixmap MugenMenuLogoPixmap( int heightPx )
{
    QImage src( QStringLiteral( ":/images/MugenLogo" ) );
    if ( src.isNull() )
        return {};

    QImage img = src.convertToFormat( QImage::Format_ARGB32 );

    int minX = img.width();
    int minY = img.height();
    int maxX = -1;
    int maxY = -1;

    for ( int y = 0; y < img.height(); ++y ) {
        auto* line = reinterpret_cast<QRgb*>( img.scanLine( y ) );
        for ( int x = 0; x < img.width(); ++x ) {
            const int r   = qRed( line[x] );
            const int g   = qGreen( line[x] );
            const int b   = qBlue( line[x] );
            const int lum = qMax( qMax( r, g ), b );

            if ( lum <= 6 ) {
                line[x] = qRgba( 0, 0, 0, 0 );
                continue;
            }

            const int ink = 255 - lum;
            if ( ink < 10 ) {
                line[x] = qRgba( 0, 0, 0, 0 );
                continue;
            }

            const int alpha = qMin( 255, ink + ink / 3 );
            line[x]          = qRgba( 255, 255, 255, alpha );

            minX = qMin( minX, x );
            minY = qMin( minY, y );
            maxX = qMax( maxX, x );
            maxY = qMax( maxY, y );
        }
    }

    if ( maxX < minX )
        return {};

    img = img.copy( minX, minY, maxX - minX + 1, maxY - minY + 1 );

    QPixmap pm = QPixmap::fromImage( img );
    return pm.scaledToHeight( heightPx, Qt::SmoothTransformation );
}

inline void ApplyMugenMenuLogo( QAction* action )
{
    if ( ! action )
        return;

    const QPixmap small = MugenMenuLogoPixmap( 18 );
    if ( small.isNull() )
        return;

    QIcon icon;
    icon.addPixmap( small, QIcon::Normal, QIcon::Off );
    const QPixmap large = MugenMenuLogoPixmap( 36 );
    if ( ! large.isNull() )
        icon.addPixmap( large, QIcon::Normal, QIcon::Off );
    action->setIcon( icon );
}

} // namespace MugenNamespace::UserInterface

#endif