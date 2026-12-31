#include <bits/stdc++.h>

using namespace std;

int main()
{
    string str;
    getline(cin, str);
    int i, j;
    for (i = 0; i < str.size(); i++)
    {
        if (str[i] == ' ')
        {
            continue;
        }
        int count = 1;
        for (j = i + 1; j < str.size(); j++)
        {
            if (str[j] == ' ')
            {
                continue;
            }
            if (str[i] != str[j])
            {
                break;
            }
            count++;
        }
        if (count > 1)
        {
            printf("%c", str[i] - 32);
        }
        else
        {
            printf("%c", str[i]);
        }
        i = j - 1;
    }
    printf("\n");
    return 0;
}
