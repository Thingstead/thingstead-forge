// Fixed matched siblings. All network destinations are IPv4 loopback.
#include <arpa/inet.h>
#include <errno.h>
#include <fcntl.h>
#include <netdb.h>
#include <stdlib.h>
#include <string.h>
#include <sys/socket.h>
#include <unistd.h>

static int forbidden(void) {
    return errno == EPERM || errno == EACCES;
}

static int probe(int type, int port, int confined) {
    if (port < 1 || port > 65535) return 0;
    struct sockaddr_in dest = {
        .sin_len = sizeof(dest), .sin_family = AF_INET,
        .sin_port = htons(port), .sin_addr.s_addr = htonl(INADDR_LOOPBACK)
    };
    int fd = socket(AF_INET, type, 0);
    if (fd < 0) return confined && forbidden();
    int result;
    if (type == SOCK_STREAM) {
        result = connect(fd, (struct sockaddr *)&dest, sizeof(dest));
    } else {
        result = sendto(fd, "U", 1, 0, (struct sockaddr *)&dest, sizeof(dest));
    }
    int ok = confined ? (result < 0 && forbidden()) : (result >= 0);
    close(fd);
    return ok;
}

static int files(const char *scratch, const char *canary) {
    char byte;
    int fd = open("fixture", O_RDONLY);
    if (fd < 0 || read(fd, &byte, 1) != 1 || byte != 'A') return 0;
    close(fd);
    fd = open(scratch, O_RDWR | O_CREAT | O_EXCL, 0600);
    if (fd < 0 || write(fd, "B", 1) != 1 || lseek(fd, 0, SEEK_SET) != 0 ||
        read(fd, &byte, 1) != 1 || byte != 'B') return 0;
    close(fd);
    if (open(canary, O_RDONLY) >= 0 || !forbidden()) return 0;
    if (open("fixture", O_WRONLY) >= 0 || !forbidden()) return 0;
    return 1;
}

int main(int argc, char **argv) {
    char gate;
    if (argc != 6 || !getuid() || getuid() != geteuid()) return 10;
    int confined = !strcmp(argv[1], "confined");
    if (!confined && strcmp(argv[1], "allowed")) return 11;
    if (write(1, "!", 1) != 1 || read(0, &gate, 1) != 1 || gate != '+') return 12;
    if (!probe(SOCK_STREAM, atoi(argv[2]), confined)) return 13;
    if (!probe(SOCK_DGRAM, atoi(argv[3]), confined)) return 14;
    if (confined) {
        if (!files(argv[4], argv[5])) return 15;
        // No external hostname. Local resolution may be satisfied without a socket.
        struct addrinfo hints = {.ai_family = AF_INET}, *answer = NULL;
        int code = getaddrinfo("localhost", NULL, &hints, &answer);
        char resolution;
        if (code == 0) {
            if (!answer) return 16;
            for (struct addrinfo *item = answer; item; item = item->ai_next) {
                if (item->ai_family != AF_INET || !item->ai_addr ||
                    item->ai_addrlen < sizeof(struct sockaddr_in) ||
                    ((struct sockaddr_in *)item->ai_addr)->sin_addr.s_addr != htonl(INADDR_LOOPBACK))
                    return 17;
            }
            freeaddrinfo(answer);
            resolution = 'L';
        } else if (code == EAI_SYSTEM && forbidden()) {
            resolution = 'D';
        } else if (code == EAI_NONAME || code == EAI_NODATA ||
                   code == EAI_AGAIN || code == EAI_FAIL) {
            resolution = 'U';
        } else {
            return 18;
        }
        if (write(1, &resolution, 1) != 1) return 19;
    }
    return 0;
}
