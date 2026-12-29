#include <bits/stdc++.h>

using namespace std;

int main()
{
    double h, r, pai = 3.14;
    scanf("%lf %lf", &h, &r);
    double volume = pai * pow(r, 2) * h / 1000;
    printf("%d\n", int(ceil(20.0 / volume)));
    return 0;
}
