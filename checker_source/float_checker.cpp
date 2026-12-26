#include "testlib.h"
#include <cmath>
#include <cstdlib>
using namespace std;

bool toDouble(const string& s, double& value) {
    char* end;
    value = strtod(s.c_str(), &end);
    return *end == '\0' && isfinite(value);
}

int main(int argc, char* argv[]) {
    // The 4th argument is the precision. testlib would take it for a report file name.
    registerTestlibCmd(min(argc, 4), argv);
    setName("float_checker");
    
    double EPS = argc > 4 ? atof(argv[4]) : 0;
    if (!(EPS > 0)) EPS = 1e-6;
    
    // Words in the answer ("Case 1: 2.5") are compared as text
    int n = 0;
    while (!ans.seekEof() && !ouf.seekEof()) {
        string ja = ans.readToken();
        string pa = ouf.readToken();
        ++n;
        if (ja == pa) continue;
        double expected, found;
        if (!toDouble(ja, expected))
            quitf(_wa, "token %d differs: expected '%s', found '%s'", n, ja.c_str(), pa.c_str());
        if (!toDouble(pa, found))
            quitf(_pe, "token %d: expected a number, found '%s'", n, pa.c_str());
        if (!doubleCompare(expected, found, EPS))
            quitf(_wa, "token %d differs: expected %.10f, found %.10f (eps=%.2e)", n, expected, found, EPS);
    }
    
    if (!ouf.seekEof()) quitf(_wa, "participant output contains extra tokens");
    if (!ans.seekEof()) quitf(_wa, "participant output misses tokens");
    
    quitf(_ok, "%d token(s)", n);
}
