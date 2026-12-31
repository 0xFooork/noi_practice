#include <bits/stdc++.h>

using namespace std;

int main()
{
    string str;
    getline(cin, str);
    stack<int> st;
    int res = 0;
    for (int i = 0; i < str.size(); i++)
    {
        int data = 0, j;
        bool flag = false;
        for (j = i; j < str.size(); j++)
        {
            if (str[j] == '.' || str[j] == '@')
            {
                break;
            }
            if (str[j] >= '0' && str[j] <= '9')
            {
                data = data * 10 + str[j] - '0';
                flag = true;
                continue;
            }
            int a = st.top();
            st.pop();
            int b = st.top();
            st.pop();
            if (str[j] == '+')
            {
                res = b + a;
            }
            else if (str[j] == '-')
            {
                res = b - a;
            }
            else if (str[j] == '*')
            {
                res = b * a;
            }
            else if (str[j] == '/')
            {
                res = b / a;
            }
            st.push(res);
        }
        if (flag)
        {
            st.push(data);
        }
        i = j;
    }
    cout << res << '\n';
    return 0;
}
