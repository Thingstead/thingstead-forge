// Run only the documented vendored build or tests. Descendants inherit seccomp.
#define main sf09d_control
#include "../../spikes/sf09d/linux/guard.c"
#undef main

int main(int argc, char **argv) {
    if (argc != 2 || getuid() != 65532 || getgid() != 65532) return 2;
    if (!strcmp(argv[1], "socket") || !strcmp(argv[1], "connect"))
        return sf09d_control(argc, argv);
    int build = !strcmp(argv[1], "build");
    if (!build && strcmp(argv[1], "test")) return 2;
    if (!access("/tmp/build", F_OK) || errno != ENOENT ||
        !access("/tmp/modules", F_OK) || errno != ENOENT) return 2;
    pid_t child = fork();
    if (child < 0) return 2;
    if (!child) {
        alarm(300);
        if (restrict_child()) _exit(2);
        if (build)
            execl("/go/bin/go", "go", "build", "-mod=vendor", "-o", "/tmp/forge",
                  "./cmd/thingstead-forge", (char *)NULL);
        else
            execl("/go/bin/go", "go", "test", "-mod=vendor", "-count=1", "./...", (char *)NULL);
        _exit(2);
    }
    int status;
    if (waitpid(child, &status, 0) != child || !WIFEXITED(status)) return 2;
    if (WEXITSTATUS(status)) return WEXITSTATUS(status);
    if (waitpid(-1, &status, WNOHANG) != -1 || errno != ECHILD) return 2;
    if (build) {
        FILE *file = fopen("/tmp/forge", "rb");
        if (!file) return 2;
        char buffer[16384];
        size_t n;
        while ((n = fread(buffer, 1, sizeof(buffer), file)))
            if (fwrite(buffer, 1, n, stdout) != n) return 2;
        if (ferror(file) || fclose(file)) return 2;
    }
    return 0;
}
