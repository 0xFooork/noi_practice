#include <bits/stdc++.h>

using namespace std;

/*
f(i,j) = f(i+1, j) + f(i, j+1)
*/

int main()
{
    // freopen("P1002.in", "r", stdin);
    ios::sync_with_stdio(false);
    cin.tie(nullptr);
    long long f[40][40] = {0}, s[40][40] = {0};
    int n, m, a, b;
    scanf("%d %d %d %d", &n, &m, &a, &b);
    s[a][b] = 1;
    s[a + 2][b + 1] = 1;
    if (b >= 1)
    {
        s[a + 2][b - 1] = 1;
    }
    s[a + 1][b + 2] = 1;
    if (b >= 2)
    {
        s[a + 1][b - 2] = 1;
    }
    if (a >= 1)
    {
        s[a - 1][b + 2] = 1;
        if (b >= 2)
        {
            s[a - 1][b - 2] = 1;
        }
    }
    if (a >= 2)
    {
        s[a - 2][b + 1] = 1;
        if (b >= 1)
        {
            s[a - 2][b - 1] = 1;
        }
    }

    for (int i = 0; i <= n; i++)
    {
        for (int j = 0; j <= m; j++)
        {
            if (s[i][j] == 1)
            {
                continue;
            }

            if (i == 0 && j == 0)
            {
                f[i][j] = 1;
            }
            else if (i >= 1 && j == 0)
            {
                f[i][j] = f[i - 1][j];
            }
            else if (i == 0 && j >= 1)
            {
                f[i][j] = f[i][j - 1];
            }
            else
            {
                f[i][j] = f[i][j - 1] + f[i - 1][j];
            }
        }
    }
    printf("%lld\n", f[n][m]);

    return 0;
}
