#include <cstdio>
#include <string>
int main(){std::string s;for(int i=0;i<100000;i++)s+="ab";printf("%zu\n",s.size());}
