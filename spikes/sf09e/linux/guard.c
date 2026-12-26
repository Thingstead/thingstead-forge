// Reuse the original syscall filter and its two positive-control children.
// The standalone arm launches only the extracted CLI, including stdio MCP.
#define main sf09d_control
#include "../../sf09d/linux/guard.c"
#undef main

int main(int argc, char **argv) {
    if (argc < 2 || getuid() != 65532 || getgid() != 65532) return 1;
    if (!strcmp(argv[1], "socket") || !strcmp(argv[1], "connect"))
        return sf09d_control(argc, argv);
    if (strcmp(argv[1], "--help") && strcmp(argv[1], "discover") &&
        strcmp(argv[1], "explain") && strcmp(argv[1], "recall") &&
        strcmp(argv[1], "mcp") &&
        !(argc == 3 && !strcmp(argv[1], "init") && !strcmp(argv[2], "--help"))) return 1;
    pid_t child = fork();
    if (child < 0) return 1;
    if (!child) {
        alarm(15);
        if (restrict_child()) _exit(2);
        argv[0] = "/Forge Test/thingstead-forge";
        execv(argv[0], argv);
        _exit(3);
    }
    int status;
    if (waitpid(child, &status, 0) != child || !WIFEXITED(status) ||
        WEXITSTATUS(status) != 0) return 1;
    if (access("/dev/shm", W_OK) || !access("/dev/shm/hook-fired", F_OK) ||
        errno != ENOENT) return 1;
    // PID 1 also adopts orphaned descendants in the disposable container.
    return waitpid(-1, &status, WNOHANG) == -1 && errno == ECHILD ? 0 : 1;
}
