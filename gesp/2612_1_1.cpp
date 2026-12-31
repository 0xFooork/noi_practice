#include <bits/stdc++.h>

using namespace std;

int main()
{
    ios::sync_with_stdio(false);
    cin.tie(nullptr);

    int n, p, s;
    cin >> n;
    cin >> p;
    cin >> s;
    int need = (p % 2 == 0) ? (p / 2) + 1 : (p / 2 + 1) + 1;
    int lack = n * need - s;
    if (lack < 0)
    {
        cout << 0 << '\n';
    }
    else
    {
        cout << lack << '\n';
    }

    return 0;
}
