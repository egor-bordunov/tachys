#include <stdio.h>
#include <stdlib.h>
typedef struct{double x,y,vx,vy,m;}T;
int main(void){int n=10000;T*t=(T*)calloc(n,sizeof*t);for(int i=0;i<n;i++){t[i].vx=i%3;t[i].vy=1;t[i].m=1;}
for(int s=0;s<2000;s++)for(int i=0;i<n;i++){t[i].x+=t[i].vx*0.01;t[i].y+=t[i].vy*0.01;}
double sum=0;for(int i=0;i<n;i++)sum+=t[i].x+t[i].y;printf("%.15g\n",sum);}
