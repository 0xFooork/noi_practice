#include <bits/stdc++.h>

using namespace std;

int main()
{
    int a, b, res = 0;
    scanf("%d %d", &a, &b);
    for (int i = a; i <= b; i++)
    {
        if (i % 4 == 0)
        {
            if (i % 100 == 0 && i % 400 != 0)
            {
                continue;
            }
            res++;
        }
    }
    printf("%d\n", res);
    return 0;
}
