#include "task5.h"
#include "tree.h"
#include "stack.h"
#include <iostream>
using namespace std;

void insertBST(CBNode<int>*& root, int v) {
    CBNode<int>** cur = &root;
    while (*cur) {
        if (v == (*cur)->value) return;
        cur = v < (*cur)->value ? &(*cur)->left : &(*cur)->right;
    }
    *cur = new CBNode<int>{v};
}

void clearBST(CBNode<int>* root) {
    Stack<CBNode<int>*> st;
    if (root) st.SPush(root);
    while (!st.SEmpty()) {
        auto* node = st.STop();
        st.SPop();
        if (node->left) st.SPush(node->left);
        if (node->right) st.SPush(node->right);
        delete node;
    }
}

void task5() {
    CBNode<int>* root = nullptr;
    int v;
    while (cin >> v && v != 0) insertBST(root, v);
    if (cin.fail() && !cin.eof()) {
        cout << "ОШИБКА: ожидалось целое число" << endl;
        clearBST(root);
        return;
    }
    Stack<CBNode<int>*> st;
    auto* cur = root;
    while (cur || !st.SEmpty()) {
        while (cur) { st.SPush(cur); cur = cur->left; }
        cur = st.STop();
        st.SPop();
        if (!cur->left && !cur->right) cout << cur->value << ' ';
        cur = cur->right;
    }
    cout << endl;
    clearBST(root);
}
