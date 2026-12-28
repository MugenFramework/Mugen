#include <global.hpp>

#include <Mugen/Mugen.hpp>

#include <UserInterface/Widgets/SessionGraph.hpp>
#include <UserInterface/Widgets/DemonInteracted.h>
#include <UserInterface/Widgets/TeamserverTabSession.h>
#include <UserInterface/Widgets/SessionTable.hpp>
#include <UserInterface/Widgets/ProcessList.hpp>
#include <UserInterface/Widgets/FileBrowser.hpp>
#include <Mugen/Tengu/TenguCmdDispatch.h>

#include <Util/ColorText.h>
#include <Util/AgentCapabilities.hpp>

#include <Mugen/Packager.hpp>
#include <Mugen/Connector.hpp>

#include <math.h>

#include <QKeyEvent>
#include <QRandomGenerator>
#include <QStyle>
#include <QStyleOptionGraphicsItem>
#include <QGraphicsSceneContextMenuEvent>
#include <QPixmap>

using namespace MugenNamespace::Util;

GraphWidget::GraphWidget( QWidget* parent ) : QGraphicsView( parent )
{
    GraphScene = new QGraphicsScene( this );
    GraphScene->setItemIndexMethod( QGraphicsScene::BspTreeIndex );

    setScene( GraphScene );
    setCacheMode( CacheBackground );
    setViewportUpdateMode( BoundingRectViewportUpdate );
    setRenderHint( QPainter::Antialiasing );
    setTransformationAnchor( AnchorUnderMouse );
    scaleView( qreal( 1 ) );

    MainNode = new Member {
        .Name = "MainNode",
        .Node = new Node( NodeItemType::MainNode, QString(), this ),
    };

    MainNode->Node->Session = {};

    GraphScene->addItem( MainNode->Node );

    MainNode->Node->setPos( 100, 50 );

    NodeList.push_back( MainNode );
}

Node* GraphWidget::GraphNodeAdd( SessionItem Session )
{
    auto item = new Node(
        NodeItemType::Session,
        Session.Name + " " + Session.Process + "\\" + Session.PID +
        " [" + Session.Computer + "\\" + Session.User + "]",
        this
    );

    item->NodeEdge = new Edge( MainNode->Node, item, QColor( MugenNamespace::Util::ColorText::Colors::Hex::Green ), Session.Listener );
    item->Parent   = MainNode->Node;
    item->NodeID   = Session.Name;
    item->Session  = Session;

    auto member = new Member {
        .Name = Session.Name,
        .Node = item,
    };

    GraphScene->addItem( item );
    GraphScene->addItem( item->NodeEdge );

    MainNode->Node->appendChild( item );
    NodeList.push_back( member );

    layout( MainNode->Node );

    return item;
}

void GraphWidget::GraphNodeRemove( SessionItem Session )
{
    for ( int i = 0; i < NodeList.size(); i++ )
    {
        if ( Session.Name.compare( NodeList[ i ]->Name ) == 0 )
        {
            auto* node = NodeList[ i ]->Node;
            GraphScene->removeItem( node->NodeEdge );
            GraphScene->removeItem( node );

            NodeList.erase( NodeList.begin() + i );
            MainNode->Node->removeChild( node );

            /* delete NodeList[ i ]->Node->NodeEdge;
            delete NodeList[ i ]->Node;
            delete NodeList[ i ]; */

            return;
        }
    }
}

void GraphWidget::GraphPivotNodeAdd( QString AgentID, SessionItem Session )
{
    auto item = new Node(
        NodeItemType::Session,
        Session.Name + " " + Session.Process + "\\" + Session.PID +
        " [" + Session.Computer + "\\" + Session.User + "]",
        this
    );

    item->Session = Session;

    GraphScene->addItem( item );

    const auto items = scene()->items();

    for ( QGraphicsItem* g_item : items )
    {
        if ( qgraphicsitem_cast<Node*>( g_item ) )
        {
            auto i = qgraphicsitem_cast<Node*>( g_item );
            if ( i->NodeID.compare( AgentID ) == 0 )
            {
                item->NodeID   = Session.Name;
                item->NodeEdge = new Edge( i, item, QColor( MugenNamespace::Util::ColorText::Colors::Hex::Purple ), QString( "pivot" ) );
                item->Parent   = i;
                
                i->appendChild( item );

                GraphScene->addItem( item->NodeEdge );

                layout( MainNode->Node );
                return;
            }
        }
    }

    auto agent_id = AgentID.toStdString();
    auto session  = Session.Name.toStdString();

    spdlog::error( "Parent AgentID {} not found for {}", agent_id, session );
}

void GraphWidget::GraphPivotNodeDisconnect( QString AgentID )
{
    const auto items = GraphScene->items();

    for ( QGraphicsItem* g_item : items )
    {
        if ( qgraphicsitem_cast<Edge*>( g_item ) )
        {
            auto i = qgraphicsitem_cast<Edge*>( g_item );
            if ( i->dest->NodeID.compare( AgentID ) == 0 )
            {
                i->dest->Disconnected = true;
                i->Color( QColor( MugenNamespace::Util::ColorText::Colors::Hex::Red ) );

                i->dest->update();
                i->source->update();

                return;
            }
        }
    }
}

void GraphWidget::GraphPivotNodeReconnect( QString ParentAgentID, QString ChildAgentID )
{
    const auto items = GraphScene->items();

    for ( QGraphicsItem* g_item : items )
    {
        if ( qgraphicsitem_cast<Edge*>( g_item ) )
        {
            auto i = qgraphicsitem_cast<Edge*>( g_item );
            if ( i->dest->NodeID.compare( ChildAgentID ) == 0 )
            {
                GraphScene->addItem( new Edge( GraphNodeGet( ParentAgentID ), i->dest, QColor( MugenNamespace::Util::ColorText::Colors::Hex::Purple ) ) );
                GraphScene->removeItem( i );

                // TODO: somehow remove/free i (Edge*)
                // i->source = GraphNodeGet( ParentAgentID );
                // i->dest->Disconnected = false;
                // i->Color( QColor( MugenNamespace::Util::ColorText::Colors::Hex::Purple ) );

                // i->dest->update();
                // i->source->update();

                return;
            }
        }
    }
}

void GraphWidget::itemMoved()
{
    if ( ! timerId )
        timerId = startTimer( 1000 / 25 );
}

void GraphWidget::keyPressEvent( QKeyEvent* event )
{
    switch ( event->key( ) )
    {
        case Qt::Key_Plus:
            zoomIn();
            break;

        case Qt::Key_Minus:
            zoomOut();
            break;

        default:
            QGraphicsView::keyPressEvent( event );
    }
}

void GraphWidget::timerEvent( QTimerEvent* event )
{
    Q_UNUSED( event );

    const auto  items       = scene()->items();
    auto        nodes       = QVector<Node*>();
    bool        itemsMoved  = false;

    for ( QGraphicsItem* item : items )
    {
        if ( Node* node = qgraphicsitem_cast<Node*>( item ) )
            nodes << node;
    }

    for ( Node* node : qAsConst( nodes ) )
        node->calculateForces();

    for ( Node* node : qAsConst( nodes ) )
    {
        if ( node->advancePosition() )
            itemsMoved = true;
    }

    if ( ! itemsMoved )
    {
        killTimer( timerId );
        timerId = 0;
    }
}

void GraphWidget::resizeEvent( QResizeEvent* event )
{
    scene()->setSceneRect( 0, 0, event->size().width(), event->size().height() );

    QGraphicsView::resizeEvent( event );
}

void GraphWidget::wheelEvent( QWheelEvent* event )
{
    scaleView( pow( 2., event->angleDelta().y() / 500.0 ) );
}

void GraphWidget::drawBackground( QPainter* painter, const QRectF& rect )
{
    Q_UNUSED( rect );

    // Shadow
    auto sceneRect  = this->sceneRect();
    auto gradient   = QLinearGradient( sceneRect.topLeft(), sceneRect.bottomRight() );
    auto Background = MugenNamespace::Util::ColorText::Colors::Hex::Background;

    gradient.setColorAt( 0, QColor( Background ) );

    painter->fillRect( rect.intersected( sceneRect ), gradient );
    painter->setBrush( Qt::NoBrush );
    painter->drawRect( sceneRect );
}

void GraphWidget::scaleView( qreal scaleFactor )
{
    qreal factor = transform().scale( scaleFactor, scaleFactor ).mapRect( QRectF( 0, 0, 1, 1 ) ).width();
    if ( factor < 1 || factor > 50 )
        return;

    scale( scaleFactor, scaleFactor );
}

void GraphWidget::shuffle()
{
    const auto items = scene()->items();

    for ( QGraphicsItem* item : items )
    {
        if ( qgraphicsitem_cast<Node*>( item ) )
            item->setPos( -150 + QRandomGenerator::global()->bounded( 300 ), -150 + QRandomGenerator::global()->bounded( 300 ) );
    }
}

void GraphWidget::zoomIn()
{
    scaleView( qreal( 1.2 ) );
}

void GraphWidget::zoomOut()
{
    scaleView( 1 / qreal( 1.2 ) );
}

Node *GraphWidget::GraphNodeGet( QString AgentID )
{
    const auto items = GraphScene->items();

    for ( QGraphicsItem* g_item : items )
    {
        if ( qgraphicsitem_cast<Node*>( g_item ) )
        {
            auto i = qgraphicsitem_cast<Node*>( g_item );
            if ( i->NodeID.compare( AgentID ) == 0 )
            {
                return i;
            }
        }
    }

    return nullptr;
}

// Initialize node properties for layout
void GraphWidget::initNode(Node* v)
{
    v->Modifier = 0;
    v->Thread   = nullptr;
    v->Ancestor = v;
    for (Node* w : v->Children) {
        initNode(w);
    }
}

// Entry function for layout
void GraphWidget::layout(Node* T)
{
    initNode(T);

    firstWalk(T);
    // m = 50 to shift position to positive axes
    secondWalk(T, 50, 0);
}

// Calculate preliminary x-coordinates for all nodes
void GraphWidget::firstWalk(Node* v)
{
    if (v->Children.empty()) { // If leaf node
        if (v->Parent && v != v->Parent->Children[0]) {
            auto leftSibling = std::prev(std::find(v->Parent->Children.cbegin(), v->Parent->Children.cend(), v));
            v->Prelim = (*leftSibling)->Prelim + Y_SEP;
        } else {
            v->Prelim = 0;
        }
    } else { // Non-leaf node
        Node* defaultAncestor = v->Children[0];

        for (Node* w : v->Children) {
            firstWalk(w);
            apportion(w, defaultAncestor); 
        }

        executeShifts(v);

        // Compute the node's preliminary x-coordinate based on children's positions
        double midpoint = (v->Children[0]->Prelim + v->Children.back()->Prelim) / 2;

        if (v->Parent && v != v->Parent->Children[0]) {
            auto leftSibling = *std::prev(std::find(v->Parent->Children.cbegin(), v->Parent->Children.cend(), v));
            v->Prelim = leftSibling->Prelim + Y_SEP;
            v->Modifier = v->Prelim - midpoint;
        } else {
            v->Prelim = midpoint;
        }
    }
}

// Adjusts spacing between subtrees to ensure they don't overlap
void GraphWidget::apportion(Node* v, Node*& defaultAncestor)
{
    if (v != v->Parent->Children[0]) {
        auto leftSibling = *std::prev(std::find(v->Parent->Children.cbegin(), v->Parent->Children.cend(), v));
        Node* vip = v;
        Node* vop = v;
        Node* vim = leftSibling;
        Node* vom = vip->Parent->Children[0];

        double sip = vip->Modifier;
        double sop = vop->Modifier;
        double sim = vim->Modifier;
        double som = vom->Modifier;

        while (nextRight(vim) && nextLeft(vip)) {
            vim = nextRight(vim);
            vip = nextLeft(vip);
            vom = nextLeft(vom);
            vop = nextRight(vop);
            vop->Ancestor = v;

            // Calculate how much to shift the trees apart
            double shift = (vim->Prelim + sim) - (vip->Prelim + sip) + Y_SEP;

            if (shift > 0) {
                // Move the current subtree apart from the previous subtree
                moveSubtree(ancestor(vim, v, defaultAncestor), v, shift);
                sip += shift;
                sop += shift;
            }

            sim += vim->Modifier;
            sip += vip->Modifier;
            som += vom->Modifier;
            sop += vop->Modifier;
        }

        if (nextRight(vim) && !nextRight(vop)) {
            vop->Thread = nextRight(vim);
            vop->Modifier += sim - sop;
        }

        if (nextLeft(vip) && !nextLeft(vom)) {
            vom->Thread = nextLeft(vip);
            vom->Modifier += sip - som;
            defaultAncestor = v;
        }
    }
}

// Move the subtree rooted at wp so it's shifted away from the subtree rooted at wm
void GraphWidget::moveSubtree(Node* wm, Node* wp, double shift)
{
    // Find the indices of wm and wp in their parent's children list
    auto wmIndex = std::distance(wp->Parent->Children.cbegin(), std::find(wp->Parent->Children.cbegin(), wp->Parent->Children.cend(), wm));
    auto wpIndex = std::distance(wp->Parent->Children.cbegin(), std::find(wp->Parent->Children.cbegin(), wp->Parent->Children.cend(), wp));

    // Number of subtrees is the difference in their indices
    int subtrees = wpIndex - wmIndex;

    if (subtrees != 0) {
        wp->Change -= shift / subtrees;
        wp->Shift += shift;
        wm->Change += shift / subtrees;
        wp->Prelim += shift;
        wp->Modifier += shift;
    }
}

// Helper function to get the leftmost child or thread (left contour)
Node* GraphWidget::nextLeft(Node* v)
{
    if (!v->Children.empty())
        return v->Children[0];
    else
        return v->Thread;
}

// Helper function to get the rightmost child or thread (right contour)
Node* GraphWidget::nextRight(Node* v)
{
    if (!v->Children.empty())
        return v->Children.back();
    else
        return v->Thread;
}

// Get the ancestor of vim that is in the same subtree as v, or return defaultAncestor
Node* GraphWidget::ancestor(Node* vim, Node* v, Node*& defaultAncestor)
{
    if (vim->Ancestor->Parent == v->Parent) {
        return vim->Ancestor;
    } else {
        return defaultAncestor;
    }
}

// Propagate the shifts down to ensure subtrees are moved accordingly
void GraphWidget::executeShifts(Node* v)
{
    double shift = 0;
    double change = 0;

    for (int i = v->Children.size() - 1; i >= 0; i--) {
        Node* w = v->Children[i];
        w->Prelim += shift;
        w->Modifier += shift;
        change += w->Change;
        shift += w->Shift + change;
    }
}

// Walk the tree again to assign final x and y coordinates to each node
void GraphWidget::secondWalk(Node* v, double m, double depth)
{
    v->setPos((depth * X_SEP) + 100, v->Prelim + m);

    for (Node* w : v->Children) {
        secondWalk(w, m + v->Modifier, depth + 1);
    }
}

// ==================================================
// =================== Edge Class ===================
// ==================================================
Edge::Edge( Node* sourceNode, Node* destNode, QColor Color, QString Label )
    : source( sourceNode ), dest( destNode ), color( Color ), label( Label )
{
    setAcceptedMouseButtons( Qt::NoButton );

    source->addEdge( this );
    dest->addEdge( this );

    adjust();
}

Node* Edge::sourceNode() const
{
    return source;
}

Node* Edge::destNode() const
{
    return dest;
}

void Node::contextMenuEvent( QGraphicsSceneContextMenuEvent* event )
{
    if ( NodeType == NodeItemType::MainNode )
        return;

    auto MenuStyle = QString(
            "QMenu {"
            "    background-color: #111118;"
            "    color: #f0f0ee;"
            "    border: 1px solid #2a2a3f;"
            "}"
            "QMenu::separator {"
            "    background: #2a2a3f;"
            "}"
            "QMenu::item:selected {"
            "    background: #2a2a3f;"
            "}"
            "QAction {"
            "    background-color: #111118;"
            "    color: #f0f0ee;"
            "}"
    );

    auto Agent     = Util::SessionItem{};

    for ( auto s : MugenX::Teamserver.Sessions )
    {
        if ( s.Name.compare( NodeID ) == 0 )
        {
            Agent = s;
            break;
        }
    }

    auto separator  = new QAction();
    auto separator2 = new QAction();
    auto separator3 = new QAction();
    auto separator4 = new QAction();

    separator->setSeparator( true );
    separator2->setSeparator( true );
    separator3->setSeparator( true );
    separator4->setSeparator( true );

    auto SessionMenu     = QMenu();
    auto SessionExplorer = QMenu( "Explorer" );
    auto TenguExplorer   = QMenu( "Explorer" );

    SessionExplorer.addAction( "Process List" );
    SessionExplorer.addAction( "File Explorer" );
    SessionExplorer.setStyleSheet( MenuStyle );

    TenguExplorer.addAction( "Process List" );
    TenguExplorer.addAction( "File Explorer" );
    TenguExplorer.setStyleSheet( MenuStyle );

    SessionMenu.addAction( "Interact" );
    SessionMenu.addAction( separator );

    {
        const bool explorer =
            Util::SessionHasCapability( Agent, Util::AgentCap::ProcessList )
            || Util::SessionHasCapability( Agent, Util::AgentCap::FileBrowser );

        if ( explorer )
        {
            if ( Util::SessionDisplayKind( Agent ).compare( QStringLiteral( "tengu" ), Qt::CaseInsensitive ) == 0 )
                SessionMenu.addAction( TenguExplorer.menuAction() );
            else
                SessionMenu.addAction( SessionExplorer.menuAction() );
            SessionMenu.addAction( separator2 );
        }
    }

    SessionMenu.addAction( "Export" );
    SessionMenu.addAction( separator3 );

    if ( Agent.Marked.compare( "Dead" ) != 0 )
        SessionMenu.addAction( "Mark as Dead" );
    else
        SessionMenu.addAction( "Mark as Alive" );

    SessionMenu.addAction( "Hide" );
    SessionMenu.addAction( separator4 );
    SessionMenu.addAction( "Remove" );

    if ( Util::SessionHasCapability( Agent, Util::AgentCap::ExitThreadProcess ) )
    {
        auto ExitMenu = QMenu( "Exit" );

        ExitMenu.addAction( "Thread" );
        ExitMenu.addAction( "Process" );
        ExitMenu.setStyleSheet( MenuStyle );

        SessionMenu.addAction( ExitMenu.menuAction() );
    }
    else if ( Util::SessionHasCapability( Agent, Util::AgentCap::Console ) )
    {
        SessionMenu.addAction( "Exit" );
    }

    SessionMenu.setStyleSheet( MenuStyle );

    auto *action = SessionMenu.exec( event->screenPos() );

    if ( action )
    {
        for ( auto & Session : MugenX::Teamserver.Sessions )
        {
            // TODO: make that on Session receive
            if ( Session.InteractedWidget == nullptr )
            {
                Session.InteractedWidget                 = new UserInterface::Widgets::DemonInteracted;
                Session.InteractedWidget->SessionInfo    = Session;
                Session.InteractedWidget->TeamserverName = MugenX::Teamserver.Name;
                Session.InteractedWidget->setupUi( new QWidget );
            }

            if ( Session.Name.compare( NodeID ) == 0 )
            {
                if ( action->text().compare( "Interact" ) == 0 )
                {
                    MugenX::Teamserver.TabSession->OpenConsoleTab( Session );
                }
                else if ( action->text().compare( "Mark as Dead" ) == 0 )
                {
                    auto Marked = QString();
                    Marked = "Dead";
                    MugenApplication->MugenAppUI.MarkSessionAs( Session, Marked );
                }
                else if ( action->text().compare( "Mark as Alive" ) == 0 )
                {
                    auto Marked = QString();
                    Marked = "Alive";
                    MugenApplication->MugenAppUI.MarkSessionAs( Session, Marked );
                }
                else if ( action->text().compare( "Hide" ) == 0 )
                {
                    auto Package = new Util::Packager::Package;
                    Package->Head = Util::Packager::Head_t {
                        .Event = Util::Packager::Session::Type,
                        .User  = MugenX::Teamserver.User.toStdString(),
                        .Time  = CurrentTime().toStdString(),
                    };
                    Package->Body = Util::Packager::Body_t {
                        .SubEvent = Util::Packager::Session::SetHidden,
                        .Info = {
                            { "AgentID", NodeID.toStdString() },
                            { "Hidden",  "true" },
                        }
                    };
                    MugenX::Connector->SendPackage( Package );
                }
                else if ( action->text().compare( "Mark as Dead" ) == 0 || action->text().compare( "Mark as Alive" ) == 0 )
                {
                    for ( int i = 0; i <  MugenX::Teamserver.TabSession->SessionTableWidget->SessionTableWidget->rowCount(); i++ )
                    {
                        auto AgentID = MugenX::Teamserver.TabSession->SessionTableWidget->SessionTableWidget->item( i, 0 )->text();

                        if ( AgentID.compare( NodeID ) == 0 )
                        {
                            auto Package = new Util::Packager::Package;

                            Package->Head = Util::Packager::Head_t {
                                    .Event= Util::Packager::Session::Type,
                                    .User = MugenX::Teamserver.User.toStdString(),
                                    .Time = CurrentTime().toStdString(),
                            };

                            auto Marked = QString();

                            if ( action->text().compare( "Mark as Alive" ) == 0 )
                            {
                                Marked = "Alive";
                                Session.Marked = Marked;

                                auto Icon = ( Session.Elevated.compare( "true" ) == 0 ) ?
                                            WinVersionIcon( Session.OS, true ) :
                                            WinVersionIcon( Session.OS, false );

                                MugenX::Teamserver.TabSession->SessionTableWidget->SessionTableWidget->item( i, 0 )->setIcon( Icon );

                                for ( int j = 0; j < MugenX::Teamserver.TabSession->SessionTableWidget->SessionTableWidget->columnCount(); j++ )
                                {
                                    MugenX::Teamserver.TabSession->SessionTableWidget->SessionTableWidget->item( i, j )->setBackground( QColor( Util::ColorText::Colors::Hex::Background ) );
                                    MugenX::Teamserver.TabSession->SessionTableWidget->SessionTableWidget->item( i, j )->setForeground( QColor( Util::ColorText::Colors::Hex::Foreground ) );
                                }
                            }
                            else if ( action->text().compare( "Mark as Dead" ) == 0 )
                            {
                                Marked = "Dead";
                                Session.Marked = Marked;

                                MugenX::Teamserver.TabSession->SessionTableWidget->SessionTableWidget->item( i, 0 )->setIcon( QIcon( ":/icons/DeadWhite" ) );

                                for ( int j = 0; j < MugenX::Teamserver.TabSession->SessionTableWidget->SessionTableWidget->columnCount(); j++ )
                                {
                                    MugenX::Teamserver.TabSession->SessionTableWidget->SessionTableWidget->item( i, j )->setBackground( QColor( Util::ColorText::Colors::Hex::CurrentLine ) );
                                    MugenX::Teamserver.TabSession->SessionTableWidget->SessionTableWidget->item( i, j )->setForeground( QColor( Util::ColorText::Colors::Hex::Comment ) );
                                }
                            }

                            Package->Body = Util::Packager::Body_t {
                                    .SubEvent = Util::Packager::Session::MarkAs,
                                    .Info = {
                                            { "AgentID", AgentID.toStdString() },
                                            { "Marked",  Marked.toStdString() },
                                    }
                            };

                            MugenX::Connector->SendPackage( Package );
                        }
                    }
                }
                else if ( action->text().compare( "Export" ) == 0 )
                {
                    Session.Export();
                }
                else if ( action->text().compare( "Remove" ) == 0 )
                {
                    // TODO: Add a function to Session item that removes itself from the session table and graph.
                    for ( int i = 0; i < MugenX::Teamserver.TabSession->SessionTableWidget->SessionTableWidget->rowCount(); i++ )
                    {
                        auto Row = MugenX::Teamserver.TabSession->SessionTableWidget->SessionTableWidget->item( i, 0 )->text();

                        if ( Row.compare( Session.Name ) == 0 )
                        {
                            MugenX::Teamserver.TabSession->SessionTableWidget->SessionTableWidget->removeRow( i );
                        }
                    }

                    delete NodeEdge;
                    delete this;
                }
                else if ( action->text().compare( "Thread" ) == 0 || action->text().compare( "Process" ) == 0 )
                {
                    Session.InteractedWidget->DemonCommands->Execute.Exit( Util::gen_random( 8 ).c_str(), action->text().toLower() );
                }
                if ( Session.MagicValue == DemonMagicValue )
                {
                    if ( action->text().compare( "Process List" ) == 0 )
                    {
                        auto TabName = QString( "[" + NodeID + "] Process List" );

                        if ( Session.ProcessList == nullptr )
                        {
                            Session.ProcessList = new UserInterface::Widgets::ProcessList;
                            Session.ProcessList->setupUi( new QWidget );
                            Session.ProcessList->Session = Session;
                            Session.ProcessList->Teamserver = MugenX::Teamserver.Name;

                            MugenX::Teamserver.TabSession->NewBottomTab( Session.ProcessList->ProcessListWidget, TabName.toStdString() );
                        }
                        else
                        {
                            MugenX::Teamserver.TabSession->NewBottomTab( Session.ProcessList->ProcessListWidget, TabName.toStdString() );
                        }

                        Session.InteractedWidget->DemonCommands->Execute.ProcList( Util::gen_random( 8 ).c_str(), true );
                    }
                    else if ( action->text().compare( "File Explorer" ) == 0 )
                    {
                        auto TabName = QString( "[" + NodeID + "] File Explorer" );

                        if ( Session.FileBrowser == nullptr )
                        {
                            Session.FileBrowser = new FileBrowser;
                            Session.FileBrowser->setupUi( new QWidget );
                            Session.FileBrowser->SessionID = Session.Name;

                            MugenX::Teamserver.TabSession->NewBottomTab( Session.FileBrowser->FileBrowserWidget, TabName.toStdString(), "" );
                            Session.InteractedWidget->DemonCommands->Execute.FS( Util::gen_random( 8 ).c_str(), "dir;ui", "." );
                        }
                        else
                        {
                            MugenX::Teamserver.TabSession->NewBottomTab( Session.FileBrowser->FileBrowserWidget, TabName.toStdString(), "" );
                        }
                    }
                }
                else if ( Session.MagicValue == TenguMagicValue )
                {
                    if ( action->text().compare( "Process List" ) == 0 )
                    {
                        auto TabName = QString( "[" + NodeID + "] Process List" );

                        if ( Session.ProcessList == nullptr )
                        {
                            Session.ProcessList = new UserInterface::Widgets::ProcessList;
                            Session.ProcessList->setupUi( new QWidget );
                            Session.ProcessList->Session = Session;
                            Session.ProcessList->Teamserver = MugenX::Teamserver.Name;

                            MugenX::Teamserver.TabSession->NewBottomTab( Session.ProcessList->ProcessListWidget, TabName.toStdString() );
                        }
                        else
                        {
                            MugenX::Teamserver.TabSession->NewBottomTab( Session.ProcessList->ProcessListWidget, TabName.toStdString() );
                        }

                        auto TaskID = QString( Util::gen_random( 8 ).c_str() );
                        if ( Session.InteractedWidget->TenguCmds )
                            Session.InteractedWidget->TenguCmds->SendTask( TaskID, "ps;ui" );
                    }
                    else if ( action->text().compare( "File Explorer" ) == 0 )
                    {
                        auto TabName = QString( "[" + NodeID + "] File Explorer" );

                        if ( Session.FileBrowser == nullptr )
                        {
                            Session.FileBrowser = new FileBrowser;
                            Session.FileBrowser->setupUi( new QWidget );
                            Session.FileBrowser->SessionID = Session.Name;
                            Session.FileBrowser->IsTengu   = true;

                            MugenX::Teamserver.TabSession->NewBottomTab( Session.FileBrowser->FileBrowserWidget, TabName.toStdString(), "" );

                            auto TaskID = QString( Util::gen_random( 8 ).c_str() );
                            if ( Session.InteractedWidget->TenguCmds )
                                Session.InteractedWidget->TenguCmds->SendTask( TaskID, "ls;ui ." );
                        }
                        else
                        {
                            MugenX::Teamserver.TabSession->NewBottomTab( Session.FileBrowser->FileBrowserWidget, TabName.toStdString(), "" );
                        }
                    }
                }

            }
        }

    }

    delete separator;
    delete separator2;
    delete separator3;
    delete separator4;
}

void Edge::adjust()
{
    if ( ! source || ! dest )
        return;

    auto line   = QLineF( mapFromItem( source, 0, 0 ), mapFromItem( dest, 0, 0 ) );
    auto length = line.length();

    prepareGeometryChange();

    if ( length > qreal( 20. ) )
    {
        auto edgeSpace  = 50;
        auto edgeOffset = QPointF( ( line.dx() * edgeSpace ) / length, ( line.dy() * edgeSpace ) / length );

        sourcePoint = line.p1() + edgeOffset;
        destPoint   = line.p2() - edgeOffset;
    }
    else
    {
        sourcePoint = destPoint = line.p1();
    }
}

QRectF Edge::boundingRect() const
{
    if ( ! source || ! dest )
        return QRectF();

    qreal penWidth  = 1;
    qreal extra     = ( penWidth + arrowSize ) / 2.0;

    return QRectF( sourcePoint, QSizeF( destPoint.x() - sourcePoint.x(), destPoint.y() - sourcePoint.y()) )
            .normalized()
            .adjusted( -extra, -extra, extra, extra );
}

void Edge::paint( QPainter* painter, const QStyleOptionGraphicsItem*, QWidget* )
{
    if ( ! source || ! dest )
        return;

    auto line = QLineF( sourcePoint, destPoint );
    if ( qFuzzyCompare( line.length(), qreal( 0. ) ) )
        return;

    // Draw the arrows
    auto angle         = std::atan2( -line.dy(), line.dx() );

    auto sourceArrowP1 = sourcePoint + QPointF( sin( angle + M_PI / 3 ) * arrowSize, cos( angle + M_PI / 3 ) * arrowSize );
    auto sourceArrowP2 = sourcePoint + QPointF( sin( angle + M_PI - M_PI / 3 ) * arrowSize, cos( angle + M_PI - M_PI / 3 ) * arrowSize );
    auto destArrowP1   = destPoint   + QPointF( sin( angle - M_PI / 3 ) * arrowSize, cos( angle - M_PI / 3 ) * arrowSize );
    auto destArrowP2   = destPoint   + QPointF( sin( angle - M_PI + M_PI / 3 ) * arrowSize, cos( angle - M_PI + M_PI / 3 ) * arrowSize );

    // Draw the line itself
    painter->setPen( QPen( color, 2, Qt::SolidLine, Qt::RoundCap, Qt::RoundJoin ) );
    painter->drawLine( line );
    painter->setBrush( color );

    if ( source->NodeType == NodeItemType::MainNode )
        painter->drawPolygon( QPolygonF() << line.p1() << sourceArrowP1 << sourceArrowP2 );
    else
        painter->drawPolygon( QPolygonF() << line.p2() << destArrowP1 << destArrowP2 );

    if ( !label.isEmpty() )
    {
        auto mid  = QPointF( ( sourcePoint.x() + destPoint.x() ) / 2.0,
                             ( sourcePoint.y() + destPoint.y() ) / 2.0 );
        auto font = QFont( "Monospace", 7 );
        painter->setFont( font );
        painter->setPen( QPen( color.lighter( 160 ) ) );
        painter->drawText( mid + QPointF( 4, -4 ), label );
    }
}

void Edge::Color( QColor color )
{
    this->color = color;
}

// ==================================================
// =================== Node Class ===================
// ==================================================
Node::Node( NodeItemType NodeType, QString NodeLabel, GraphWidget* graphWidget ) : graph( graphWidget )
{
    this->NodeType  = NodeType;
    this->NodeLabel = NodeLabel;

    if ( NodeType == NodeItemType::MainNode )
        this->NodePainterSize = QRectF( -40, -50, 80, 80 );
    else
        this->NodePainterSize = QRectF( -150, -150, 400, 230 );

    setFlag( ItemIsMovable );
    setFlag( ItemSendsGeometryChanges );
    setCacheMode( DeviceCoordinateCache );
    setZValue( -1 );
}

void Node::appendChild( Node* child )
{
    Children.push_back(child);
}

void Node::removeChild( Node* child )
{
    auto it = std::find(Children.cbegin(), Children.cend(), child);
    if (it != Children.end())
        Children.erase(it);
}

QRectF Node::boundingRect() const
{
    return NodePainterSize;
}

void Node::addEdge( Edge* edge )
{
    edgeList << edge;
    edge->adjust();
}

QVector<Edge*> Node::edges() const
{
    return edgeList;
}

void Node::calculateForces()
{
    auto xvel = qreal( 0 );
    auto yvel = qreal( 0 );

    if ( ! scene() || scene()->mouseGrabberItem() == this )
    {
        newPos = pos();
        return;
    }

    if ( qAbs( xvel ) < 0.1 && qAbs( yvel ) < 0.1 )
        xvel = yvel = 0;

    auto sceneRect = scene()->sceneRect();

    newPos = pos() + QPointF( xvel, yvel );
    newPos.setX( qMin( qMax( newPos.x(), sceneRect.left() + 10 ), sceneRect.right()  - 10 ) );
    newPos.setY( qMin( qMax( newPos.y(), sceneRect.top()  + 10 ), sceneRect.bottom() - 10 ) );
}

void Node::mouseMoveEvent( QGraphicsSceneMouseEvent* event )
{
    QGraphicsItem::mouseMoveEvent( event );
}

bool Node::advancePosition()
{
    if ( newPos == pos() )
        return false;

    setPos( newPos );
    return true;
}

QPainterPath Node::shape() const
{
    auto path = QPainterPath();

    path.addEllipse( NodePainterSize );

    return path;
}

void Node::paint( QPainter *painter, const QStyleOptionGraphicsItem* option, QWidget* )
{
    if ( NodeType == NodeItemType::Nothing )
    {
        return;
    }
    else if ( NodeType == NodeItemType::MainNode )
    {
        auto image1 = QImage( ":/images/SessionMugen" );

        painter->drawImage( NodePainterSize, image1 );

        return;
    }
    else if ( NodeType == NodeItemType::Session )
    {
        auto text   = NodeLabel.split( " " );
        auto image1 = ( Session.Elevated.compare( "true" ) == 0 ) ?
                      WinVersionImage( Session.OS, true ) :
                      WinVersionImage( Session.OS, false );

        if ( Disconnected )
        {
            image1 = GrayScale( image1 );
        }
        else
        {
            for ( auto& session : MugenX::Teamserver.Sessions )
            {
                if ( session.Name.compare( NodeID ) == 0 )
                {
                    if ( session.Marked.compare( "Dead" ) == 0 )
                        image1 = GrayScale( image1 );
                }
            }
        }

        painter->drawImage( QRectF( -40, -35, 90, 90 ), image1 );
        painter->setPen( QPen( Qt::white ) );
        painter->drawText( -90, 60, text[ 0 ] + " @ " + text[ 1 ] );
        painter->drawText( -80, 75, text[ 2 ] );

        return;
    }
    else
        return;
}

QVariant Node::itemChange( GraphicsItemChange change, const QVariant& value )
{
    switch ( change )
    {
        case ItemPositionHasChanged:
        {
            for ( Edge* edge : qAsConst( edgeList ) )
                edge->adjust();

            graph->itemMoved();

            break;
        }
        default: break;
    };

    return QGraphicsItem::itemChange( change, value );
}

void Node::mousePressEvent( QGraphicsSceneMouseEvent* event )
{
    update();
    QGraphicsItem::mousePressEvent( event );
}

void Node::mouseReleaseEvent( QGraphicsSceneMouseEvent* event )
{
    update();
    QGraphicsItem::mouseReleaseEvent( event );
}
