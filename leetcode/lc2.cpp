#include <iostream>

using namespace std;

struct ListNode
{
    int val;
    ListNode *next;
    ListNode() : val(0), next(nullptr) {}
    ListNode(int x) : val(x), next(nullptr) {}
    ListNode(int x, ListNode *next) : val(x), next(next) {}
};

/**
 * Definition for singly-linked list.
 * struct ListNode {
 *     int val;
 *     ListNode *next;
 *     ListNode() : val(0), next(nullptr) {}
 *     ListNode(int x) : val(x), next(nullptr) {}
 *     ListNode(int x, ListNode *next) : val(x), next(next) {}
 * };
 */
class Solution
{
public:
    ListNode *flip(ListNode *l)
    {
        ListNode *prev = nullptr;
        ListNode *curr = l;
        while (curr != nullptr)
        {
            ListNode *next = curr->next;
            curr->next = prev;
            prev = curr;
            curr = next;
        }
        return prev;
    }

    ListNode *flip_new(const ListNode *l)
    {
        ListNode *result = nullptr;

        while (l != nullptr)
        {
            result = new ListNode(l->val, result);
            l = l->next;
        }

        return result;
    }

    ListNode *addTwoNumbers(ListNode *l1, ListNode *l2)
    {
        ListNode *l = new ListNode();
        ListNode *tmp = l;
        bool carry_flag = false;
        while (l1->next != nullptr && l2->next != nullptr)
        {
            tmp->val = (l1->val + l2->val) % 10;
            if (carry_flag)
            {
                tmp->val++;
                carry_flag = false;
            }
            if (l1->val + l2->val >= 10)
            {
                carry_flag = true;
            }
            l1 = l1->next;
            l2 = l2->next;
            tmp->next = new ListNode();
            tmp = tmp->next;
        }
        while (l1->next != nullptr)
        {
            tmp->val = l1->val;
            if (carry_flag)
            {
                tmp->val++;
                carry_flag = false;
            }
            l1 = l1->next;
            tmp->next = new ListNode();
            tmp = tmp->next;
        }
        while (l2->next != nullptr)
        {
            tmp->val = l2->val;
            if (carry_flag)
            {
                tmp->val++;
                carry_flag = false;
            }
            l2 = l2->next;
            tmp->next = new ListNode();
            tmp = tmp->next;
        }
        return l;
    }
};

int main(int argc, char *argv[])
{
    Solution s1;
    ListNode l1 = ListNode{2, new ListNode(4, new ListNode(3))};
    ListNode l2 = ListNode{5, new ListNode(6, new ListNode(4))};

    ListNode *l1_flip = s1.flip_new(&l1);

    ListNode *l3 = s1.addTwoNumbers(&l1, &l2);
    while (l3->next != nullptr)
    {
        cout << l3->val;
    }
    cout << endl;

    return 0;
}