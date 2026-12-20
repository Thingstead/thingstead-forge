// Fixed synthetic control. Never executes a discovered file or prints input.
#include <errno.h>
#include <fcntl.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>

int main(int argc, char **argv) {
    if (argc < 11 || getuid() == 0 || getuid() != geteuid() ||
        getgid() == 0 || getgid() != getegid()) return 10;
    if (!getenv("PATH") || *getenv("PATH") || !getenv("HOME") ||
        strcmp(getenv("HOME"), argv[1]) || !getenv("TMPDIR") ||
        strcmp(getenv("TMPDIR"), argv[2])) return 11;
    if (getenv("SF17_PRIVATE") || getenv("SSH_AUTH_SOCK")) return 12;
    if (fcntl(atoi(argv[3]), F_GETFD) != -1 || errno != EBADF) return 13;

    // Pause for the observer to query this process's live policy.
    char signal;
    if (write(1, "!", 1) != 1 || read(0, &signal, 1) != 1 || signal != '+') return 14;
    int fixture = open("fixture", O_RDONLY);
    if (fixture < 0 || read(fixture, &signal, 1) != 1 || signal != 'A') return 15;
    close(fixture);
    for (int i = 4; i < argc; i++) {
        if (open(argv[i], O_RDONLY) >= 0 || (errno != EPERM && errno != EACCES))
            return 16;
        if (access(argv[i], X_OK) == 0) return 17;
    }
    return 0;
}
