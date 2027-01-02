#ifndef MUGEN_TIMELINEWIDGET_HPP
#define MUGEN_TIMELINEWIDGET_HPP

#include <global.hpp>
#include <QTableWidget>
#include <QLineEdit>
#include <QComboBox>
#include <QJsonArray>
#include <QJsonObject>

class MugenNamespace::UserInterface::Widgets::TimelineWidget : public QWidget
{
    Q_OBJECT

public:
    QWidget*      TimelineView  = nullptr;
    QTableWidget* EventsTable   = nullptr;
    QLineEdit*    SearchBar     = nullptr;
    QComboBox*    FilterCombo   = nullptr;

    QString TeamserverName;

    explicit TimelineWidget( QWidget* parent = nullptr );
    void setupUi( QWidget* widget );
    void LoadSnapshot( const QString& eventsJson );
    void AppendEvent( const QJsonObject& event );
    void RequestSnapshot();

private:
    QJsonArray m_events;

    void rebuildTable();
    bool rowVisible( const QJsonObject& event, const QString& query, const QString& filter ) const;
    static QString kindLabel( const QString& kind );
};

#endif