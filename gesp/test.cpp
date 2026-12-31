#include <bits/stdc++.h>

using namespace std;

int main()
{
    float a = 0.3, b = 0.1, c = 0.2;

    if (fabs(a - 0.3) <= 1e-6)
    {
        cout << "fabs" << '\n';
    }

    if (0.1 + 0.2 == a)
    {
        cout << "hello" << '\n';
    }

    cout << a << b << '\n';
    a, b = b, a;
    cout << a << b << '\n';
    return 0;
}
