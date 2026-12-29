#include <stdio.h>
#include <stdlib.h>

int main(void){int n=20000000;bool*w=(bool*)calloc(n,1);int c=0;for(int i=2;i<n;i++)if(!w[i]){c++;for(long j=(long)i*i;j<n;j+=i)w[j]=1;}printf("%d\n",c);}
