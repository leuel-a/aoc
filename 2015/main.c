#include <stdio.h>
#include <stdlib.h>

typedef struct {
    int **items;
    size_t count;
    size_t capacity;
} Position;

#define da_append(ps, p)                                                       \
    do {                                                                       \
        if (ps.count >= ps.capacity) {                                         \
            if (ps.capacity == 0) {                                            \
                ps.capacity = 256;                                             \
            } else {                                                           \
                ps.capacity *= 2;                                              \
            }                                                                  \
            ps.items = realloc(ps.items, ps.capacity * sizeof(*ps.items));     \
        }                                                                      \
        ps.items[ps.count++] = p;                                              \
    } while (0);

int main() {
    FILE *file;
    long size = 0;
    Position ps;
    int position[2] = {0, 0};
    char *content, *token;

    file = fopen("./input.txt", "rb");
    fseek(file, 0, SEEK_END);
    size = ftell(file);
    rewind(file);

    content = malloc(size + 1);
    fread(content, 1, size, file);

    da_append(ps, position);
    for (int i = 0; content[i] != '\n'; i++) {
        switch (content[i]) {
        case '>':
            break;
        case '<':
            break;
        case '^':
            break;
        case 'v':
            break;
        default:
            printf("NOT RECOGNIZED\n");
            break;
        }
    }

    fclose(file);
    free(content);
    return 0;
}
