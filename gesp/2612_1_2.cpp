#include <bits/stdc++.h>

using namespace std;

int main()
{
    int n, k, b, day = 0, curr = 0;
    cin >> n >> k >> b;
    while (1)
    {
        day++;
        curr++;
        if (day % k == 0)
        {
            curr += b;
        }
        if (curr >= n)
        {
            break;
        }
    }
    cout << day << '\n';
    return 0;
}
