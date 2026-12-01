#include "task2.h"
#include <fstream>
#include <sstream>
#include <iostream>
using namespace std;

void task2(int argc, char** argv) {
    string file, query;
    for (int i = 2; i < argc; ++i) {
        string arg = argv[i];
        if (arg == "--file" && i + 1 < argc) file = argv[++i];
        else if (arg == "--query" && i + 1 < argc) query = argv[++i];
        else { cout << "ОШИБКА: неверный аргумент" << endl; return; }
    }
    StringSet set;
    auto execute = [&](const string& line, bool loading) {
        string op, value, extra;
        stringstream ss(line);
        if (!(ss >> op >> value) || ss >> extra) {
            if (!line.empty()) cout << "ОШИБКА: ожидается команда и элемент" << endl;
            return;
        }
        if (op == "SETADD") set.add(value);
        else if (op == "SETDEL") set.del(value);
        else if (op == "SET_AT") {
            if (!loading) cout << (set.contains(value) ? "TRUE" : "FALSE") << endl;
            return;
        } else { cout << "ОШИБКА: неизвестная команда" << endl; return; }
        if (!loading && !file.empty()) {
            ofstream output(file, ios::app);
            if (!(output << op << ' ' << value << '\n')) cout << "ОШИБКА: запись файла" << endl;
        }
    };
    if (!file.empty()) {
        ifstream input(file);
        string line;
        while (getline(input, line)) execute(line, true);
        if (input.bad()) { cout << "ОШИБКА: чтение файла" << endl; return; }
    }
    if (!query.empty()) execute(query, false);
    else {
        string line;
        while (getline(cin, line)) execute(line, false);
    }
}
