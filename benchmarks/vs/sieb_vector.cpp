#include <cstdio>
#include <vector>
int main(){int n=20000000;std::vector<bool>w(n);int c=0;for(int i=2;i<n;i++)if(!w[i]){c++;for(long j=(long)i*i;j<n;j+=i)w[j]=true;}printf("%d\n",c);}
