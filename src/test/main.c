#include <stdarg.h>
#include <stdio.h>
#include <stdbool.h>

void Grobbit();

void Print(int n) {
    printf("%d\n", n);
}

void PrintN(int count, ...) {
    va_list args;
    va_start(args, count);

    for (int i = 0; i < count; i++) {
        if (i > 0) {
            printf(" ");
        }
        int num = va_arg(args, int);
        printf("%d", num);
    }
    printf("\n");
    va_end(args);
}

void PrintLnInt(int n) {
    printf("%d\n", n);
}

void PrintLnBool(bool n) {
    printf("%d\n", n);
}

int main() {
    Grobbit();
    //PrintN(2, 1, 2);
}

