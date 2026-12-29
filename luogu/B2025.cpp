#include <bits/stdc++.h>

using namespace std;

int main()
{
    ios::sync_with_stdio(false);
    cin.tie(nullptr);
    int l = 5;
    int num = 1;
    int blank_num;
    bool add_flag = true;
    for (int i = 0; i < l; i++)
    {
        blank_num = (l - num) / 2;
        for (int j = 0; j < blank_num; j++)
        {
            cout << ' ';
        }
        for (int j = 0; j < num; j++)
        {
            cout << '*';
        }
        cout << '\n';
        if (add_flag)
        {
            num += 2;
        }
        else
        {
            num -= 2;
        }
        if (num == l)
        {
            add_flag = false;
        }
    }
    return 0;
}
