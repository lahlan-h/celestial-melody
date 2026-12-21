#ifndef CELESTIAL_PANEL_LISTENER_H
#define CELESTIAL_PANEL_LISTENER_H

// Listens for the app on a SOCK_SEQPACKET socket at the path, mode 0660, first removing a socket file
// that an earlier run left behind. With for_app_group the socket is given to the group "celestial"
// when the system has one, so that the app, which is not root, may connect. Returns the listening
// descriptor, or -1 having said why.
int ListenForApp(const char *path, bool for_app_group);

#endif  // CELESTIAL_PANEL_LISTENER_H
