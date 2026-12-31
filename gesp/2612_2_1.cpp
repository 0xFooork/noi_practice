#include <bits/stdc++.h>
using namespace std;

int main()
{
	int l, r;
	cin >> l >> r;
	int res = 0;
	for (int i = l; i <= r; i++)
	{
		int a = i / 10;
		int b = i % 10;
		if (a == b + 1 || a + 1 == b)
		{
			res++;
		}
	}
	cout << res << '\n';
	return 0;
}
