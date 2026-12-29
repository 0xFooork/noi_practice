#include <bits/stdc++.h>
using namespace std;

int main(int argc, char *argv[])
{
    ios::sync_with_stdio(false);
    cin.tie(nullptr);

    double t;
    int n;
    scanf("%lf", &t);
    scanf("%d", &n);
    printf("%.3f\n%d\n", t / n, n * 2);

    return 0;
}
