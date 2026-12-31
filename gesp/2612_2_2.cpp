#include <bits/stdc++.h>
using namespace std;
int main()
{
    int n;
    cin >> n;
    int k = 0;
    for (int i = 1; i <= n; i++)
    {
        string str;
        for (int j = 0; j < i; j++)
        {
            str = str + to_string(k);
            k++;
            if (k > 9)
            {
            	k = 0;
			}
        }
        if (i % 2 == 0)
        {
            reverse(str.begin(), str.end());
        }
        cout << str << '\n';
    }
    return 0;
}
