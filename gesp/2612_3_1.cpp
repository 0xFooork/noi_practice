#include <bits/stdc++.h>

using namespace std;

int calc_sum(int n)
{
	int count = 0;
	n &= 255;
	while(n)
	{
		n &= n-1;
		count++;
	}
	return count;
}

int main()
{
	int n, res = 0;
	scanf("%d", &n);
	int last, curr;
	scanf("%d", &curr);
	res = max(res, calc_sum(curr));
	last = curr;
	for (int i = 1; i < n; i++)
	{
		scanf("%d", &curr);
		curr ^= last;
		last = curr; // why forget this line when first edit
		res = max(res, calc_sum(curr)); 
	}
	
	printf("%d\n", res);
	
	return 0;
}
 
