#include "listener.h"

#include <errno.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/socket.h>
#include <sys/stat.h>
#include <sys/un.h>
#include <unistd.h>

#include "process.h"

namespace {

constexpr char kAppGroup[] = "celestial";

enum class Lookup { kFound, kNoSuchGroup, kFailed };

// Finds a group's id in /etc/group. Read by hand because getgrnam() in a statically linked program
// loads the C library's shared objects at run time, and a release must not depend on what is installed.
Lookup FindGroup(const char *name, gid_t *id) {
  FILE *groups = fopen("/etc/group", "r");
  if (groups == nullptr) {
    Log("cannot read /etc/group: %s", strerror(errno));
    return Lookup::kFailed;
  }

  const size_t name_length = strlen(name);
  Lookup result = Lookup::kNoSuchGroup;
  char line[1024];
  while (fgets(line, sizeof(line), groups) != nullptr) {
    // name:password:id:members
    if (strncmp(line, name, name_length) != 0 || line[name_length] != ':') continue;

    const char *password_end = strchr(line + name_length + 1, ':');
    char *id_end = nullptr;
    const long value = password_end == nullptr ? -1 : strtol(password_end + 1, &id_end, 10);
    if (value < 0 || id_end == password_end + 1) {
      Log("/etc/group has no usable id for the group %s", name);
      result = Lookup::kFailed;
    } else {
      *id = static_cast<gid_t>(value);
      result = Lookup::kFound;
    }
    break;
  }

  fclose(groups);
  return result;
}

bool RemoveStaleSocket(const char *path) {
  struct stat existing;
  if (lstat(path, &existing) != 0) {
    if (errno == ENOENT) return true;
    Log("cannot look at %s: %s", path, strerror(errno));
    return false;
  }
  if (!S_ISSOCK(existing.st_mode)) {
    Log("%s exists and is not a socket: refusing to replace it", path);
    return false;
  }
  if (unlink(path) != 0) {
    Log("cannot remove the old socket %s: %s", path, strerror(errno));
    return false;
  }
  return true;
}

bool GiveToAppGroup(const char *path) {
  gid_t group;
  switch (FindGroup(kAppGroup, &group)) {
    case Lookup::kFailed:
      return false;
    case Lookup::kNoSuchGroup:
      return true;
    case Lookup::kFound:
      break;
  }

  if (chown(path, static_cast<uid_t>(-1), group) != 0) {
    Log("cannot give %s to the group %s: %s", path, kAppGroup, strerror(errno));
    return false;
  }
  return true;
}

bool OpenToApp(const char *path, bool for_app_group) {
  if (for_app_group && !GiveToAppGroup(path)) return false;

  if (chmod(path, 0660) != 0) {
    Log("cannot set the mode of %s: %s", path, strerror(errno));
    return false;
  }
  return true;
}

bool StartListening(int listener, const char *path) {
  // One client at a time, and a new connection replaces the old one: nothing ever queues for long
  if (listen(listener, 1) != 0) {
    Log("cannot listen at %s: %s", path, strerror(errno));
    return false;
  }
  return true;
}

}  // namespace

int ListenForApp(const char *path, bool for_app_group) {
  sockaddr_un address{};
  address.sun_family = AF_UNIX;
  if (strlen(path) >= sizeof(address.sun_path)) {
    Log("the socket path %s is longer than the %zu characters a socket address holds", path,
        sizeof(address.sun_path) - 1);
    return -1;
  }
  strcpy(address.sun_path, path);

  if (!RemoveStaleSocket(path)) return -1;

  const int listener = socket(AF_UNIX, SOCK_SEQPACKET | SOCK_CLOEXEC | SOCK_NONBLOCK, 0);
  if (listener < 0) {
    Log("cannot create a socket: %s", strerror(errno));
    return -1;
  }

  // Born closed to everyone but its owner, and opened to the group only once the group is right
  const mode_t previous_mask = umask(0177);
  const int bound = bind(listener, reinterpret_cast<const sockaddr *>(&address), sizeof(address));
  const int bind_error = errno;
  umask(previous_mask);
  if (bound != 0) {
    Log("cannot listen at %s: %s", path, strerror(bind_error));
    close(listener);
    return -1;
  }

  if (!OpenToApp(path, for_app_group) || !StartListening(listener, path)) {
    close(listener);
    unlink(path);
    return -1;
  }

  return listener;
}
