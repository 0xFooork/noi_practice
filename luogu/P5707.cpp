#include <bits/stdc++.h>

using namespace std;

int main()
{
    ios::sync_with_stdio(false);
    cin.tie(nullptr);

    int s, v;
    scanf("%d %d", &s, &v);
    int t = s % v == 0 ? s / v : s / v + 1;
    t += 10;
    int h = t / 60;
    int m = t % 60;

    if (m > 0)
    {
        h++;
        m = 60 - m;
    }
    if (h <= 8)
    {
        h = 8 - h;
    }
    else
    {
        h = 32 - h;
    }
    printf("%02d:%02d\n", h, m);

    return 0;
}
