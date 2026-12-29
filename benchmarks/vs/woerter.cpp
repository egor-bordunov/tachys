#include <cstdio>
#include <string>
#include <unordered_map>
int main(){std::unordered_map<std::string,int>m;std::string w[]={"der","hund","und","die","katze","vogel","haus","baum"};for(unsigned i=0;i<3000000;i++)m[w[(i*7)%8]]++;printf("%d %zu\n",m["hund"],m.size());}
