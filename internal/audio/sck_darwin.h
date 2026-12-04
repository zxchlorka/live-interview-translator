#include <stdint.h>

// Returns 0 on success; on failure fills err (malloc'd, caller frees).
// perm is set to 1 when the failure is a missing Screen Recording permission.
int sck_list_apps(char **json, char **err, int *perm);
// Starts capture of all audio (bundleID == "") or one app. handle is passed
// back to goSCKAudio. Returns an opaque stream pointer or NULL with err set.
void *sck_start(const char *bundleID, uintptr_t handle, char **err, int *perm);
void sck_stop(void *stream);
