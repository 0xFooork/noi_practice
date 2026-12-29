#include <bits/stdc++.h>

using namespace std;

int main(int argc, char *argv[])
{
    ios::sync_with_stdio(false);
    cin.tie(nullptr);
    double d;
    cin >> d;
    string s = to_string(d);

    while (s.back() == '0')
    {
        s.pop_back();
    }
    if (s.back() == '.')
    {
        s.pop_back();
    }

    reverse(s.begin(), s.end());
    cout << s << '\n';

    return 0;
}
