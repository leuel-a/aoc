#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#define DELIMITER "x"

int solutionPartOne(FILE* file) {
    int   count = 3, dimensions[3], surface_area, result = 0, face1 = 0, face2 = 0, face3 = 0, slack, value;
    char *endptr, content[256], *token;

    while (fgets(content, 256, file)) {
        count = 3;

        token = strtok(content, DELIMITER);
        while (token && count > 0) {
            value                      = strtol(token, &endptr, 10);
            dimensions[abs(count - 3)] = value;
            token                      = strtok(NULL, DELIMITER);

            count--;
        }

        // SA = 2*l*w + 2*w*h + 2*h*l
        // surface_area = (2 * (dimensions[0] * dimensions[1])) + (2 * (dimensions[1] * dimensions[2])) + (2 * (dimensions[2] * dimensions[0]));

        face1 = dimensions[0] * dimensions[1];
        face2 = dimensions[1] * dimensions[2];
        face3 = dimensions[0] * dimensions[2];

        slack = face1 < face2 ? face1 : face2;
        slack = slack < face3 ? slack : face3;

        surface_area = 2 * face1 + 2 * face2 + 2 * face3;
        result += surface_area + slack;
    }
    return result;
}

int solutionPartTwo(FILE* file) {
    char content[256], *token, *endptr;
    int  dimensions[3], count = 3, value = 0;
    int  perimeter1, perimeter2, perimeter3, ribbon, result = 0;

    while (fgets(content, 256, file)) {
        token = strtok(content, DELIMITER);

        count = 3;
        while (token && count > 0) {
            value                      = strtol(token, &endptr, 10);
            dimensions[abs(count - 3)] = value;
            token                      = strtok(NULL, DELIMITER);

            count--;
        }

        perimeter1 = dimensions[0] + dimensions[1];
        perimeter2 = dimensions[1] + dimensions[2];
        perimeter3 = dimensions[0] + dimensions[2];

        ribbon = perimeter1 < perimeter2 ? perimeter1 : perimeter2;
        ribbon = ribbon < perimeter3 ? ribbon : perimeter3;

        result += (2 * ribbon) + (dimensions[0] * dimensions[1] * dimensions[2]);
    }

    return result;
}

int main() {
    FILE* file;
    int   result = 0;

    file = fopen("./input.txt", "rb");
    if (file == NULL) {
        return 1;
    }

    result = solutionPartTwo(file);
    printf("%d\n", result);

    fclose(file);
    return 0;
}
