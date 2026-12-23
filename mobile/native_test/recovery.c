#include <stdio.h>
#include <string.h>
#include "libqv.h"

// Only fresh, in-memory fixtures. This program never accesses app storage.
int main(void) {
    char original[1024] = {0}, backup[1024] = {0}, restored[1024] = {0};
    char first[64], second[64];
    int n = QVCreate(original, sizeof(original));
    if (n <= 0 || QVInspect(original, n, first, 64) != 64) return 1;
    int m = QVRewrap(original, n, backup, sizeof(backup));
    if (m <= 0 || (n == m && !memcmp(original, backup, n))) return 2;
    int k = QVRewrap(backup, m, restored, sizeof(restored));
    if (k <= 0 || QVInspect(restored, k, second, 64) != 64 ||
        memcmp(first, second, 64)) return 3;
    char *secret = strstr(backup, "\"Secret\":\"");
    if (!secret) return 4;
    secret += strlen("\"Secret\":\"");
    *secret = *secret == 'A' ? 'B' : 'A';
    if (QVInspect(backup, m, second, 64) >= 0 ||
        QVRewrap(backup, m, restored, sizeof(restored)) >= 0) return 5;
    puts("PASS: Android native creation, export, restore, identity and wrong-code rejection");
    return 0;
}
