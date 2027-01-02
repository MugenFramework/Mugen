#ifndef MUGEN_NAVSIDEBARWIDGET_HPP
#define MUGEN_NAVSIDEBARWIDGET_HPP

#include <global.hpp>
#include <QWidget>
#include <QPushButton>
#include <QButtonGroup>
#include <QVBoxLayout>

namespace MugenNamespace::UserInterface::Widgets
{

class NavSidebarWidget : public QWidget
{
    Q_OBJECT

public:
    explicit NavSidebarWidget( QWidget* parent = nullptr );
    void setupUi();
    void setActive( const QString& id );

signals:
    void navigated( const QString& id );

private:
    QButtonGroup* Buttons = nullptr;

    QPushButton* addNavButton( QVBoxLayout* layout, const QString& id, const QString& label, const QString& tip );
};

}

#endif