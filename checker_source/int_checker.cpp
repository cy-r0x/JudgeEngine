#include "testlib.h"
using namespace std;

bool isInteger(const string& s) {
    size_t start = s[0] == '-' ? 1 : 0;
    return s.size() > start && s.find_first_not_of("0123456789", start) == string::npos;
}

int main(int argc, char* argv[]) {
    registerTestlibCmd(argc, argv);
    setName("int_checker");
    
    // Compared as text, so answers may also hold words ("Case 1: 5") or numbers over 64 bits
    int n = 0;
    while (!ans.seekEof() && !ouf.seekEof()) {
        string ja = ans.readToken();
        string pa = ouf.readToken();
        ++n;
        if (ja == pa) continue;
        if (isInteger(ja) && !isInteger(pa))
            quitf(_pe, "token %d: expected an integer, found '%s'", n, pa.c_str());
        quitf(_wa, "token %d differs: expected '%s', found '%s'", n, ja.c_str(), pa.c_str());
    }
    
    if (!ouf.seekEof()) quitf(_wa, "participant output contains extra tokens");
    if (!ans.seekEof()) quitf(_wa, "participant output misses tokens");
    
    quitf(_ok, "%d token(s)", n);
}
