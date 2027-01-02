#include <UserInterface/Widgets/NavSidebarWidget.hpp>

#include <QVBoxLayout>
#include <QLabel>
#include <QAbstractButton>

using namespace MugenNamespace::UserInterface::Widgets;

NavSidebarWidget::NavSidebarWidget( QWidget* parent ) : QWidget( parent ) {}

void NavSidebarWidget::setupUi()
{
    setObjectName( QStringLiteral( "NavSidebar" ) );
    setFixedWidth( 52 );
    setStyleSheet(
        "QWidget#NavSidebar { background:#0c0c12; border-right:1px solid #2a2a3f; }"
        "QPushButton {"
        "    background:transparent; color:#8888aa; border:none; border-radius:6px;"
        "    padding:10px 4px; font-size:9px; font-weight:bold;"
        "}"
        "QPushButton:hover { color:#f0f0ee; background:#1a1a24; }"
        "QPushButton:checked { color:#ff6b9d; background:#1f1520; }"
    );

    auto* layout = new QVBoxLayout( this );
    layout->setContentsMargins( 6, 8, 6, 8 );
    layout->setSpacing( 4 );

    auto* title = new QLabel( QStringLiteral( "NAV" ), this );
    title->setAlignment( Qt::AlignCenter );
    title->setStyleSheet( QStringLiteral( "color:#555; font-size:8px; letter-spacing:2px;" ) );
    layout->addWidget( title );

    Buttons = new QButtonGroup( this );
    Buttons->setExclusive( true );

    addNavButton( layout, QStringLiteral( "sessions" ), QStringLiteral( "SES" ),
                  QStringLiteral( "Sessions (table)" ) );
    addNavButton( layout, QStringLiteral( "ops" ), QStringLiteral( "OPS" ),
                  QStringLiteral( "Ops hub" ) );
    addNavButton( layout, QStringLiteral( "resources" ), QStringLiteral( "RES" ),
                  QStringLiteral( "Teamserver resources" ) );
    addNavButton( layout, QStringLiteral( "scripts" ), QStringLiteral( "PY" ),
                  QStringLiteral( "Python scripts manager" ) );

    layout->addStretch();
    setActive( QStringLiteral( "sessions" ) );
}

QPushButton* NavSidebarWidget::addNavButton( QVBoxLayout* vbox, const QString& id, const QString& label, const QString& tip )
{
    auto* btn = new QPushButton( label, this );
    btn->setCheckable( true );
    btn->setCursor( Qt::PointingHandCursor );
    btn->setToolTip( tip );
    btn->setProperty( "navId", id );
    Buttons->addButton( btn );

    connect( btn, &QPushButton::clicked, this, [this, id]() {
        emit navigated( id );
    } );

    vbox->addWidget( btn );
    return btn;
}

void NavSidebarWidget::setActive( const QString& id )
{
    if ( !Buttons )
        return;
    for ( auto* btn : Buttons->buttons() )
    {
        if ( btn->property( "navId" ).toString() == id )
        {
            btn->setChecked( true );
            break;
        }
    }
}