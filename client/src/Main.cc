#include <global.hpp>
#include <Mugen/Mugen.hpp>
#include <QTimer>

#include <cstdlib>
#include <iostream>
#include <unistd.h>

namespace {

void mugenForceQtXcbUnlessWaylandWanted()
{
    if ( std::getenv( "MUGEN_QT_USE_WAYLAND" ) != nullptr )
        return;
    setenv( "QT_QPA_PLATFORM", "xcb", 1 );
}

// Before main: KDE/Plasma often exports QT_QPA_PLATFORM=wayland without qtwayland5.
__attribute__( ( constructor( 101 ) ) ) void mugenQtPlatformEarly()
{
    mugenForceQtXcbUnlessWaylandWanted();
}

} // namespace

static void printBanner()
{
    const bool color = isatty( STDOUT_FILENO );
    const char* pink  = color ? "\033[38;2;255;107;157m" : "";
    const char* blue  = color ? "\033[34m" : "";
    const char* reset = color ? "\033[0m" : "";

    std::cout << pink << R"(     _______           _______  _______  _
    (       )│\     /│(  ____ \(  ____ \( (    /│
    │ () () ││ )   ( ││ (    \/│ (    \/│  \  ( │
    │ ││ ││ ││ │   │ ││ │      │ (__    │   \ │ │
    │ │(_)│ ││ │   │ ││ │ ____ │  __)   │ (\ \) │
    │ │   │ ││ │   │ ││ │ \_  )│ (      │ │ \   │
    │ )   ( ││ (___) ││ (___) ││ (____/\│ )  \  │
    │/     \│(_______)(_______)(_______/│/    )_)
)" << reset
              << "  \t" << pink << "無限" << reset
              << " - " << blue << "infinite" << reset
              << " - open source, no limits\n\n"
              << std::flush;
}

auto main(
    int    argc,
    char** argv
) -> int {
    mugenForceQtXcbUnlessWaylandWanted();

    auto MugenApp = QApplication( argc, argv );
    auto Status   = 0;

    printBanner();

    QGuiApplication::setWindowIcon( QIcon( ":/Mugen.ico" ) );

    MugenNamespace::MugenApplication = new MugenNamespace::MugenSpace::Mugen( new QMainWindow );
    MugenNamespace::MugenApplication->Init( argc, argv );

    Status = QApplication::exec();

    spdlog::info( "Mugen Application status: {}", Status );

    return Status;
}
