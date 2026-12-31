#include <bits/stdc++.h>

using namespace std;

int main()
{
    int h, m, s;
    char c;
    scanf("%d %d %d %c", &h, &m, &s, &c);
    int res = h * 3600 + m * 60 + s;
    if (c == 'P')
    {
        res += 12 * 3600;
    }
    printf("%d\n", res);
}
