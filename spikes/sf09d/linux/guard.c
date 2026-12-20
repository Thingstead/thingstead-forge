// Native Linux x64 test instrument. The filter stacks with Docker's defaults.
#define _GNU_SOURCE
#include <errno.h>
#include <linux/audit.h>
#include <linux/filter.h>
#include <linux/seccomp.h>
#include <signal.h>
#include <stddef.h>
#include <stdio.h>
#include <string.h>
#include <sys/prctl.h>
#include <sys/socket.h>
#include <sys/syscall.h>
#include <sys/wait.h>
#include <unistd.h>

#define KILL BPF_STMT(BPF_RET | BPF_K, SECCOMP_RET_KILL_PROCESS)
#define DENY(n) BPF_JUMP(BPF_JMP | BPF_JEQ | BPF_K, SYS_##n, 0, 1), KILL

static int restrict_child(void) {
    struct sock_filter rules[] = {
        BPF_STMT(BPF_LD | BPF_W | BPF_ABS, offsetof(struct seccomp_data, arch)),
        BPF_JUMP(BPF_JMP | BPF_JEQ | BPF_K, AUDIT_ARCH_X86_64, 1, 0), KILL,
        BPF_STMT(BPF_LD | BPF_W | BPF_ABS, offsetof(struct seccomp_data, nr)),
        BPF_JUMP(BPF_JMP | BPF_JGE | BPF_K, 0x40000000, 0, 1), KILL, // x32
        DENY(socket), DENY(connect), DENY(sendto), DENY(sendmsg), DENY(sendmmsg),
        DENY(io_uring_setup),
        BPF_STMT(BPF_RET | BPF_K, SECCOMP_RET_ALLOW),
    };
    struct sock_fprog program = {sizeof rules / sizeof rules[0], rules};
    return prctl(PR_SET_NO_NEW_PRIVS, 1, 0, 0, 0) ||
           prctl(PR_SET_SECCOMP, SECCOMP_MODE_FILTER, &program);
}

int main(int argc, char **argv) {
    if (argc < 2 || getuid() != 65532 || getgid() != 65532) return 1;
    int test_socket = !strcmp(argv[1], "socket");
    int test_connect = !strcmp(argv[1], "connect");
    if (!test_socket && !test_connect && strcmp(argv[1], "discover") &&
        strcmp(argv[1], "explain")) return 1;
    pid_t child = fork();
    if (child < 0) return 1;
    if (!child) {
        alarm(15);
        if (restrict_child()) _exit(2);
        if (test_socket) syscall(SYS_socket, AF_INET, SOCK_STREAM, 0);
        else if (test_connect) syscall(SYS_connect, -1, NULL, 0);
        else execv("/forge", argv);
        _exit(3); // Neither a returned probe nor a failed exec is evidence.
    }
    int status;
    if (waitpid(child, &status, 0) != child) return 1;
    if (access("/dev/shm", W_OK) || !access("/dev/shm/hook-fired", F_OK) ||
        errno != ENOENT) return 1;
    if (test_socket || test_connect) {
        if (!WIFSIGNALED(status) || WTERMSIG(status) != SIGSYS) return 1;
        puts("SIGSYS");
        return 0;
    }
    return !(WIFEXITED(status) && WEXITSTATUS(status) == 0);
}
