#include <bits/stdc++.h>

using namespace std;

int main()
{
    ios::sync_with_stdio(false);
    cin.tie(nullptr);

    int a, b, c, d;
    scanf("%d %d %d %d", &a, &b, &c, &d);
    int h = c - a;
    int m;
    if (d >= b)
    {
        m = d - b;
    }
    else
    {
        m = d + 60 - b;
        h--;
    }
    printf("%d %d\n", h, m);

    return 0;
}
