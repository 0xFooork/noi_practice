#include <bits/stdc++.h>

using namespace std;

int main()
{
    ios::sync_with_stdio(false);
    cin.tie(nullptr);

    char c;
    cin >> c;
    int num = 1;
    for (int i = 0; i < 3; i++)
    {
        for (int j = 0; j < 2 - i; j++)
        {
            cout << ' ';
        }
        for (int j = 0; j < num; j++)
        {
            cout << c;
        }
        cout << '\n';
        num += 2;
    }

    return 0;
}
