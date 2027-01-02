# Client sidebar navigation (v0.3.1)

Persistent left rail on the connected teamserver tab:

| Control | Action |
|---------|--------|
| **SES** | Session table (`MainViewWidget` index 0) |
| **OPS** | Opens **Ops** bottom tab (Callbacks by default) |
| **RES** | Ops → **Resources** |
| **PY** | **Scripts** manager bottom tab |

The **View** menu and session graph (**View → Session View → Graph**) remain; the sidebar is the primary hop between operational areas.

Implementation: `NavSidebarWidget`, `TeamserverTabSession::NavigateSidebar`.