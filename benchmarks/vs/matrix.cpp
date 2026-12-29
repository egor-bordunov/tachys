#include <stdio.h>
#include <stdlib.h>
int main(void){int n=600;double*a=(double*)calloc(n*n,8),*b=(double*)calloc(n*n,8),*c=(double*)calloc(n*n,8);
for(int i=0;i<n*n;i++){a[i]=i%7;b[i]=i%5;}
for(int i=0;i<n;i++)for(int k=0;k<n;k++){double v=a[i*n+k];for(int j=0;j<n;j++)c[i*n+j]+=v*b[k*n+j];}
double s=0;for(int i=0;i<n*n;i++)s+=c[i];printf("%.15g\n",s);}
