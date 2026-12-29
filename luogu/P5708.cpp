#include <bits/stdc++.h>

using namespace std;

int main()
{
    ios::sync_with_stdio(false);
    cin.tie(nullptr);
    double a, b, c, p;
    scanf("%lf %lf %lf", &a, &b, &c);
    p = (a + b + c) / 2;
    printf("%.1f\n", pow(p * (p - a) * (p - b) * (p - c), 1.0 / 2));
    return 0;
}
