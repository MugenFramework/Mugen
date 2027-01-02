#include <Mugen/Mugen.hpp>
#include <global.hpp>

#include <UserInterface/Widgets/TimelineWidget.hpp>
#include <Mugen/Packager.hpp>
#include <Util/ColorText.h>

#include <QHeaderView>
#include <QVBoxLayout>
#include <QHBoxLayout>
#include <QLabel>
#include <QJsonDocument>

using namespace MugenNamespace::UserInterface::Widgets;

static QTableWidgetItem* cell( const QString& text )
{
    auto* item = new QTableWidgetItem( text );
    item->setFlags( item->flags() & ~Qt::ItemIsEditable );
    return item;
}

TimelineWidget::TimelineWidget( QWidget* parent ) : QWidget( parent ) {}

QString TimelineWidget::kindLabel( const QString& kind )
{
    const auto k = kind.toLower();
    if ( k == QLatin1String( "operator_login" ) ) return QStringLiteral( "Login" );
    if ( k == QLatin1String( "operator_logout" ) ) return QStringLiteral( "Logout" );
    if ( k == QLatin1String( "task_create" ) ) return QStringLiteral( "Task" );
    if ( k == QLatin1String( "agent_mark_dead" ) ) return QStringLiteral( "Mark dead" );
    return kind;
}

void TimelineWidget::setupUi( QWidget* widget )
{
    TimelineView = widget;
    auto* layout = new QVBoxLayout( widget );

    auto* toolbar = new QHBoxLayout;
    SearchBar = new QLineEdit;
    SearchBar->setPlaceholderText( QStringLiteral( "Filter…" ) );
    FilterCombo = new QComboBox;
    FilterCombo->addItem( QStringLiteral( "All events" ), QStringLiteral( "all" ) );
    FilterCombo->addItem( QStringLiteral( "Tasks" ), QStringLiteral( "task_create" ) );
    FilterCombo->addItem( QStringLiteral( "Sessions" ), QStringLiteral( "agent_mark_dead" ) );
    FilterCombo->addItem( QStringLiteral( "Operators" ), QStringLiteral( "operator" ) );
    toolbar->addWidget( new QLabel( QStringLiteral( "Timeline" ) ) );
    toolbar->addStretch();
    toolbar->addWidget( FilterCombo );
    toolbar->addWidget( SearchBar );

    EventsTable = new QTableWidget;
    EventsTable->setColumnCount( 5 );
    EventsTable->setHorizontalHeaderLabels( {
        QStringLiteral( "Time (UTC)" ),
        QStringLiteral( "Operator" ),
        QStringLiteral( "Kind" ),
        QStringLiteral( "Agent" ),
        QStringLiteral( "Detail" ),
    } );
    EventsTable->horizontalHeader()->setStretchLastSection( true );
    EventsTable->verticalHeader()->setVisible( false );
    EventsTable->setSelectionBehavior( QAbstractItemView::SelectRows );
    EventsTable->setEditTriggers( QAbstractItemView::NoEditTriggers );

    layout->addLayout( toolbar );
    layout->addWidget( EventsTable );

    connect( SearchBar, &QLineEdit::textChanged, this, [this]( const QString& ) { rebuildTable(); } );
    connect( FilterCombo, QOverload<int>::of( &QComboBox::currentIndexChanged ), this, [this]( int ) { rebuildTable(); } );
}

void TimelineWidget::RequestSnapshot()
{
    Util::Packager::Body_t body {};
    body.SubEvent = Util::Packager::OperatorTimeline::List;
    NewPackageOperatorTimeline( TeamserverName, body );
}

void TimelineWidget::LoadSnapshot( const QString& eventsJson )
{
    auto doc = QJsonDocument::fromJson( eventsJson.toUtf8() );
    if ( !doc.isArray() )
        return;
    m_events = doc.array();
    rebuildTable();
}

void TimelineWidget::AppendEvent( const QJsonObject& event )
{
    if ( event.isEmpty() )
        return;
    m_events.prepend( event );
    while ( m_events.size() > 500 )
        m_events.removeLast();
    rebuildTable();
}

bool TimelineWidget::rowVisible( const QJsonObject& event, const QString& query, const QString& filter ) const
{
    const auto kind = event[ "Kind" ].toString().toLower();
    if ( filter == QLatin1String( "task_create" ) && kind != QLatin1String( "task_create" ) )
        return false;
    if ( filter == QLatin1String( "agent_mark_dead" ) && kind != QLatin1String( "agent_mark_dead" ) )
        return false;
    if ( filter == QLatin1String( "operator" )
         && kind != QLatin1String( "operator_login" )
         && kind != QLatin1String( "operator_logout" ) )
        return false;

    const auto tokens = query.trimmed().split( QLatin1Char( ' ' ), Qt::SkipEmptyParts );
    if ( tokens.isEmpty() )
        return true;

    const auto hay = ( event[ "AtUTC" ].toString() + QLatin1Char( ' ' )
                       + event[ "Operator" ].toString() + QLatin1Char( ' ' )
                       + kindLabel( kind ) + QLatin1Char( ' ' )
                       + event[ "AgentID" ].toString() + QLatin1Char( ' ' )
                       + event[ "Detail" ].toString() ).toLower();

    for ( const auto& token : tokens )
    {
        if ( !hay.contains( token.toLower() ) )
            return false;
    }
    return true;
}

void TimelineWidget::rebuildTable()
{
    if ( !EventsTable )
        return;

    const auto query  = SearchBar ? SearchBar->text() : QString();
    const auto filter = FilterCombo ? FilterCombo->currentData().toString() : QStringLiteral( "all" );

    EventsTable->setRowCount( 0 );
    int row = 0;
    for ( const auto& val : m_events )
    {
        auto obj = val.toObject();
        if ( !rowVisible( obj, query, filter ) )
            continue;

        EventsTable->insertRow( row );
        EventsTable->setItem( row, 0, cell( obj[ "AtUTC" ].toString() ) );
        EventsTable->setItem( row, 1, cell( obj[ "Operator" ].toString() ) );
        EventsTable->setItem( row, 2, cell( kindLabel( obj[ "Kind" ].toString() ) ) );
        EventsTable->setItem( row, 3, cell( obj[ "AgentID" ].toString() ) );

        auto detail = obj[ "Detail" ].toString();
        if ( detail.startsWith( QLatin1Char( '{' ) ) )
        {
            auto doc = QJsonDocument::fromJson( detail.toUtf8() );
            if ( doc.isObject() && doc.object().contains( QStringLiteral( "command" ) ) )
                detail = doc.object()[ QStringLiteral( "command" ) ].toString();
        }
        EventsTable->setItem( row, 4, cell( detail ) );
        ++row;
    }
}