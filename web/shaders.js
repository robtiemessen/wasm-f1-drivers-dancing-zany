const HEAD = `#version 300 es
precision highp float; precision highp int; precision highp sampler2DShadow;
`;
const NOISE = `
float h1(vec2 p){p=fract(p*vec2(123.34,456.21));p+=dot(p,p+45.32);return fract(p.x*p.y);}
float h3(vec3 p){p=fract(p*.3183099+.1);p*=17.;return fract(p.x*p.y*p.z*(p.x+p.y+p.z));}
float n2(vec2 p){vec2 i=floor(p),f=fract(p);f=f*f*(3.-2.*f);return mix(mix(h1(i),h1(i+vec2(1,0)),f.x),mix(h1(i+vec2(0,1)),h1(i+vec2(1,1)),f.x),f.y);}
float n3(vec3 p){vec3 i=floor(p),f=fract(p);f=f*f*(3.-2.*f);
 return mix(mix(mix(h3(i),h3(i+vec3(1,0,0)),f.x),mix(h3(i+vec3(0,1,0)),h3(i+vec3(1,1,0)),f.x),f.y),
            mix(mix(h3(i+vec3(0,0,1)),h3(i+vec3(1,0,1)),f.x),mix(h3(i+vec3(0,1,1)),h3(i+vec3(1,1,1)),f.x),f.y),f.z);}
`;
// The circuit at night: floodlights, a grandstand with a moving crowd, barriers and the start gantry.
const CIRCUIT = `
uniform float uTime,uBeat,uKick; uniform mediump sampler2DArray uFlags; uniform sampler2D uWho; uniform int uNFl;
float box(vec2 p,vec2 c,vec2 h,float s){vec2 d=abs(p-c)-h;return smoothstep(s,-s,max(d.x,d.y));}
vec3 circuit(vec3 ro,vec3 rd,float soft){
  float y=rd.y;
  vec3 c=mix(vec3(.050,.040,.085),vec3(.006,.011,.034),smoothstep(-.02,.5,y));
  c+=vec3(.16,.075,.05)*exp(-max(y,0.)*9.);
  if(rd.z>-.05) return c;
  // grandstand
  float t=(-17.-ro.z)/rd.z; vec2 p=(ro+rd*t).xy; float s=.05+soft*.6;
  float stand=box(p,vec2(0,3.3),vec2(24.,2.7),s);
  vec2 q=p*vec2(3.4,2.9); q.x+=.5*mod(floor(q.y),2.); vec2 id=floor(q); vec2 f=fract(q)-.5;
  float r=h1(id),r2=h1(id+31.), hop=.13*abs(sin(3.14159*(uBeat*.5+r*.35)))*step(.3,r2); f.y-=hop-.08; f.x+=(r2-.5)*.22;
  float bl=.05+soft*.35, hd=smoothstep(.13+bl,.13-bl,length(f*vec2(1.,1.1)-vec2(0,.20)));
  float bd=smoothstep(bl,-bl,max(abs(f.x)-.27+max(f.y+.05,0.)*.9,f.y-.04));
  float arm=step(.72,r)*smoothstep(.05+bl,.05-bl,abs(abs(f.x)-.24-f.y*.15))*step(0.,f.y)*step(f.y,.42); float per=max(hd,max(bd,arm));
  vec3 pc=r<.30?vec3(.95,.27,.02):r<.42?vec3(.55,.03,.03):r<.54?vec3(.05,.09,.33):r<.70?vec3(.50,.50,.52):r<.78?vec3(.02,.24,.2):vec3(.07,.07,.09);
  pc=mix(pc,mix(vec3(.62,.38,.26),vec3(.20,.11,.07),step(.7,r2)),max(hd,arm));
  float tier=.55+.45*smoothstep(.0,.25,fract(p.y/1.8));
  vec3 cr=mix(vec3(.012,.013,.022),pc*(.09+.10*h1(id+7.))*tier,per*step(.07,r2));
  float tw=step(.9982,h1(id+floor(uTime*5.)))*hd; cr+=vec3(1.6,1.7,2.)*tw;
  // some of them bring a flag of a driver on the grid: waved on a pole, or held up between two hands
  if(uNFl>0){
    vec2 G=vec2(2.05,1.3), w=p/G; w.x+=.5*mod(floor(w.y),2.); vec2 k=floor(w), e=(fract(w)-.5)*G; float h=h1(k+71.), ph=h*40.;
    int who=k.y<0.||k.y>7.||abs(k.x)>15.?0:int(texelFetch(uWho,ivec2(k)+ivec2(16,0),0).r*255.+.5); // which flag this seat has, 0 for none
    if(who>0){
      float pole=step(h1(k+13.),.62); e-=(vec2(h1(k+3.),h1(k+9.))-.5)*vec2(.8,.16); e.y-=.05*abs(sin(3.14159*(uBeat*.5+h*9.)));
      float an=pole*.17*sin(1.5708*uBeat+ph); vec2 b=vec2(-.42,-.50); e=b+mat2(cos(an),-sin(an),sin(an),cos(an))*(e-b);
      float u=(e.x+.42)/.84, wv=u*6.5-uTime*mix(2.5,6.,pole)+ph; e.y+=.045*sin(wv)*mix(1.,u*1.4,pole); float es=s*.35;
      cr=mix(cr,vec3(.10,.09,.08)*tier,pole*box(e,vec2(-.435,-.08),vec2(.016,.44),es));
      vec3 fc=textureLod(uFlags,vec3(u,(.36-e.y)/.54,float(who-1)),1.+soft*5.).rgb;
      cr=mix(cr,fc*(.24+.07*cos(wv))*tier,box(e,vec2(0,.09),vec2(.42,.27),es));
    }
  }
  c=mix(c,vec3(.016,.019,.022)*(.7+.5*smoothstep(-3.,.6,p.y)),smoothstep(.62,.58,p.y)); // the ground in front of it, seen from higher up
  c=mix(c,cr,stand);
  float roof=box(p,vec2(0,6.35),vec2(24.6,.20),s); c=mix(c,vec3(.02,.022,.03),roof);
  for(int i=0;i<9;i++){float X=(float(i)-4.)*5.2; vec2 d=p-vec2(X,6.05);
    c+=vec3(.95,.97,1.1)*(.50*exp(-dot(d,d)*(5./(1.+soft*3.)))+.05/(1.+dot(d,d)*1.3));}
  // floodlight masts
  for(int i=0;i<4;i++){float X=(float(i)-1.5)*11.; float ma=box(p,vec2(X,6.),vec2(.07,4.6),s); c=mix(c,vec3(.03),ma*(1.-stand));
    for(int k=0;k<6;k++){vec2 d=p-vec2(X+(float(k%3)-1.)*.55,10.3+float(k/3)*.5); c+=vec3(1.25,1.3,1.45)*(.9*exp(-dot(d,d)*22./(1.+soft*4.))+.022/(.2+dot(d,d)));}}
  // barrier with hoardings
  t=(-11.5-ro.z)/rd.z; p=(ro+rd*t).xy; s=.02+soft*.35;
  float wall=box(p,vec2(0,.45),vec2(40.,.47),s);
  float blk=smoothstep(-.03-soft*.2,.03+soft*.2,abs(fract(p.x/3.2)-.5)-.25);
  vec3 wc=mix(vec3(.55,.02,.03),vec3(.62),blk)*(.32+.18*smoothstep(0.,.9,p.y));
  wc=mix(wc,vec3(.05),box(p,vec2(0,.86),vec2(40.,.05),s)); c=mix(c,wc,wall);
  float fen=box(p,vec2(0,1.75),vec2(40.,.85),s)*(1.-soft); vec2 g=abs(fract(p*4.)-.5);
  c=mix(c,vec3(.13,.14,.17),fen*.22*smoothstep(.44,.5,max(g.x,g.y)));
  // start gantry
  t=(-7.-ro.z)/rd.z; p=(ro+rd*t).xy; s=.012+soft*.3;
  float ga=max(box(p,vec2(0,4.15),vec2(6.5,.16),s),max(box(p,vec2(-6.3,2.),vec2(.14,2.1),s),box(p,vec2(6.3,2.),vec2(.14,2.1),s)));
  float tr=smoothstep(.10,.03,abs(abs(fract(p.x*1.6)-.5)*.32-(p.y-4.07)));
  c=mix(c,mix(vec3(.035,.038,.05),vec3(.10,.105,.13),tr*step(3.9,p.y)),ga);
  return c;
}`;
const ENV = `
// studio-style reflections: soft boxes whose edges widen with roughness
float card(vec3 d,vec3 n,float w,float r){return smoothstep(cos(w+r*.9),cos(w*(1.-r*.6)),dot(d,normalize(n)))/(1.+r*2.2);}
vec3 env(vec3 d,float r){
  vec3 c=mix(vec3(.050,.045,.052),vec3(.10,.13,.21),smoothstep(-.4,.9,d.y));
  c=mix(c,vec3(.022,.021,.025),smoothstep(.1,-.5,d.y));
  c+=vec3(3.4,3.1,2.8)*card(d,vec3(-.65,.75,.75),.36,r);
  c+=vec3(1.2,1.5,2.1)*card(d,vec3(1.,.35,.45),.30,r);
  c+=vec3(2.8,3.1,3.8)*card(d,vec3(-.9,.55,-.8),.34,r);
  c+=vec3(3.4,2.5,1.9)*card(d,vec3(1.,.6,-.75),.34,r);
  return c;}
`;
const SKIN = `
layout(location=0) in vec3 aP; layout(location=1) in vec3 aN; layout(location=2) in vec3 aT;
layout(location=3) in uvec4 aB; layout(location=4) in vec4 aW; layout(location=5) in float aO;
uniform vec4 uB[NB*3]; uniform mat4 uM,uVP;
void bone(uint b,float w,inout vec4 r0,inout vec4 r1,inout vec4 r2){int i=int(b)*3;r0+=uB[i]*w;r1+=uB[i+1]*w;r2+=uB[i+2]*w;}
`;
export const bodyVS = nb => HEAD + SKIN.replace('NB', nb) + `
out vec3 vP,vN,vT,vR,vRN,vRT; out float vO;
void main(){vec4 a=vec4(0),b=vec4(0),c=vec4(0);
 bone(aB.x,aW.x,a,b,c);bone(aB.y,aW.y,a,b,c);bone(aB.z,aW.z,a,b,c);bone(aB.w,aW.w,a,b,c);
 vec4 p=vec4(aP,1); vec4 w=uM*vec4(dot(a,p),dot(b,p),dot(c,p),1);
 vN=mat3(uM)*vec3(dot(a.xyz,aN),dot(b.xyz,aN),dot(c.xyz,aN)); vT=mat3(uM)*vec3(dot(a.xyz,aT),dot(b.xyz,aT),dot(c.xyz,aT));
 vP=w.xyz; vR=aP; vRN=aN; vRT=aT; vO=aO; gl_Position=uVP*w;}`;
export const shadowFS = HEAD + `void main(){}`;
export const bodyFS = HEAD + NOISE + ENV + `
in vec3 vP,vN,vT,vR,vRN,vRT; in float vO; out vec4 o;
uniform vec3 uCam,uKey,uColor,uSecond,uAccent,uHC,uEye; uniform float uRough,uClip,uLod; uniform int uMat,uDecal,uStyle;
uniform sampler2D uTex; uniform sampler2DShadow uSh; uniform mat4 uLVP;
float shadow(vec3 p,vec3 n){vec4 q=uLVP*vec4(p+n*.012,1);vec3 s=q.xyz/q.w*.5+.5; if(any(lessThan(s,vec3(0)))||any(greaterThan(s,vec3(1))))return 1.;
 float a=h1(gl_FragCoord.xy)*6.283,r=0.;for(int i=0;i<12;i++){float f=float(i),l=sqrt((f+.5)/12.)*.0032;float t=a+f*2.39996;r+=texture(uSh,vec3(s.xy+l*vec2(cos(t),sin(t)),s.z-.0012));}return r/12.;}
float ggx(vec3 n,vec3 v,vec3 l,float r){vec3 h=normalize(v+l);float a=r*r,nh=max(dot(n,h),0.),d=nh*nh*(a*a-1.)+1.;float D=a*a/(3.1416*d*d);float k=(r+1.)*(r+1.)/8.;
 float nl=max(dot(n,l),0.),nv=max(dot(n,v),.02);return D/(4.*(nl*(1.-k)+k)*(nv*(1.-k)+k))*nl;}
vec3 suit(vec3 p,vec3 n,vec3 base){
  float s=sign(p.x),x=abs(p.x),e=.0016; vec3 c=base;
  vec2 d=vec2(x-.165,p.y-1.265); float t=dot(d,vec2(.7071,-.7071)), u=dot(d,vec2(.7071,.7071)); // along and across the sleeve
  bool sleeve=t>.045&&u>-.075;
  #define L(a,b,v) (smoothstep(a-e,a+e,v)*smoothstep(b+e,b-e,v))
  if(sleeve){
    if(uStyle==1){c=mix(c,uSecond,smoothstep(.20-e,.20+e,t+p.z*.5));c=mix(c,uAccent,L(.185,.20,t+p.z*.5));}
    else if(uStyle==2){c=mix(c,uAccent,L(-.006,.006,p.z)*step(0.,u));c=mix(c,uSecond,L(.30,.36,t));}
    else if(uStyle==3){c=mix(c,uSecond,L(.10,.20,t-abs(p.z)*.9));c=mix(c,uAccent,L(.20,.215,t-abs(p.z)*.9));}
    else if(uStyle==5)c=mix(c,uAccent,L(.13,.165,t)+L(.21,.245,t));
    else {c=mix(c,uSecond,L(.012,.020,abs(p.z))*step(0.,u));c=mix(c,uAccent,L(.0,.006,abs(p.z))*step(0.,u));c=mix(c,uSecond,L(.31,.325,t));}
  } else if(p.y>.955){
    if(uStyle==1){float k=p.y-1.02-x*.55;c=mix(c,uSecond,smoothstep(e,-e,k));c=mix(c,uAccent,L(0.,.010,k));}
    else if(uStyle==2){float k=x-.098-.10*(1.2-p.y);c=mix(c,uSecond*.8,smoothstep(-e,e,k)*step(p.y,1.27));c=mix(c,uAccent,L(-.007,0.,k)*step(p.y,1.27));}
    else if(uStyle==3){float k=p.y-1.075+x*.75;c=mix(c,uSecond,L(-.055,0.,k));c=mix(c,uAccent,L(.004,.016,k));}
    else if(uStyle==5)c=mix(c,uAccent,max(L(1.045,1.085,p.y),L(.080,.112,x)*step(1.045,p.y)));
    else {float k=p.y-1.292+x*.15;c=mix(c,uSecond,smoothstep(-e,e,k));c=mix(c,uAccent,L(-.010,-.003,k));}
  } else {
    float k=abs(p.z+.004); float side=smoothstep(.02,.05,(x-.09)*1.+.02);
    if(uStyle==1)c=mix(c,uSecond,smoothstep(.036+e,.036-e,k)*side);
    else if(uStyle==2)c=mix(c,uAccent,smoothstep(.008+e,.008-e,k)*side);
    else if(uStyle==3){float m=p.y-.36+k*.8;c=mix(c,uSecond,smoothstep(e,-e,m));c=mix(c,uAccent,L(0.,.013,m));}
    else if(uStyle==5)c=mix(c,uAccent,L(.30,.34,p.y)+L(.40,.44,p.y));
    else {c=mix(c,uSecond,L(.010,.022,k)*side);c=mix(c,uAccent,smoothstep(.005+e,.005-e,k)*side);}
  }
  return c;}
void main(){
  if(uClip>.5&&vP.y<0.)discard;
  vec3 N=normalize(vN),V=normalize(uCam-vP),L=normalize(uKey-vP); if(dot(N,V)<0.)N=normalize(N-V*dot(N,V)*1.02);
  vec3 alb=uColor; float ro=uRough,F0=.04,ao=vO,sheen=0.,dist=length(uCam-vP); float fine=smoothstep(7.,2.,dist);
  if(uDecal==1){ alb=suit(vR,vRN,alb);
    vec2 uv=vec2(vR.x/.54+.5,1.-(vR.y-.80)/.58); float back=step(vR.z,0.); if(back>.5)uv.x=1.-uv.x;
    float m=smoothstep(.12,.35,abs(vRN.z))*step(abs(vR.x),.165)*step(.85,vR.y)*step(vR.y,1.36);
    if(m>0.){vec4 t=textureLod(uTex,vec2((uv.x+back)*.5,uv.y*.5),max(0.,log2(dist*.55)-uLod));if(t.a>0.)alb=mix(alb,pow(t.rgb/t.a,vec3(2.2)),t.a*m);}
  } else if(uDecal==2){ vec3 q=vR-uHC; vec2 uv=vec2(q.x/.26+.5,1.-(q.y+.17)/.34); float m=smoothstep(-.1,.25,vRN.z)*step(abs(q.y),.165);
    vec4 t=textureLod(uTex,vec2(uv.x*.5,.5+uv.y*.5),max(0.,log2(dist*.5)-uLod));if(t.a>0.)alb=mix(alb,pow(t.rgb/t.a,vec3(2.2)),t.a*m);
    float ca=length((q-vec3(0,-.085,.09))/vec3(.05,.03,.05)); ro+=.05*smoothstep(1.,2.,ca); }
  vec3 c=vec3(0);
  float sh=shadow(vP,N),nv=max(dot(N,V),0.);
  vec3 kc=vec3(2.45,2.26,2.04), r1d=normalize(vec3(-.75,.55,-.8)), r2d=normalize(vec3(.85,.5,-.75)), r1c=vec3(1.5,1.75,2.4), r2c=vec3(2.3,1.55,1.15);
  vec3 up=mix(vec3(.10,.085,.085),vec3(.26,.30,.40),N.y*.5+.5)+vec3(.30,.27,.25)*pow(max(dot(N,normalize(vec3(.35,.25,1.))),0.),1.5);
  if(uMat==3){ // eye
    vec3 q=vR-vec3(sign(vR.x)*uEye.x,uEye.yz); vec2 e=q.xy/.0135; float r=length(e); float a=atan(e.y,e.x);
    // parallax makes the iris sit behind the cornea
    float fib=.65+.55*n2(vec2(a*14.,r*3.))+.25*n2(vec2(a*40.,r*2.));
    vec3 iris=uColor*fib*mix(1.7,.9,smoothstep(.35,.9,r)); iris*=1.-.75*smoothstep(.78,1.,r);
    iris*=mix(.55,1.25,smoothstep(.6,-.8,e.y));
    vec3 w=vec3(.80,.77,.75)*(1.-.18*smoothstep(1.1,1.9,r)); alb=mix(iris,w,smoothstep(.94,1.05,r));
    alb=mix(vec3(.004),alb,smoothstep(.40,.47,r)); ao*=smoothstep(.0215,.002,q.y)*.55+.45; ro=.04; F0=.04;
    c=alb*(up*1.25*ao+kc*.32*max(dot(N,L)*.7+.3,0.)*mix(.5,1.,sh));
    vec3 R=reflect(-V,N); c+=(F0+.5*pow(1.-nv,5.))*env(R,.06)*1.1*ao; c+=vec3(1.)*smoothstep(.9965,.9985,dot(R,normalize(vec3(-.45,.65,1.))))*1.6;
    o=vec4(c,1);return; }
  if(uMat==2){ // hair: two shifted anisotropic lobes with strand variation
    vec3 T=normalize(vT-N*dot(vT,N)); vec3 B=cross(N,T); vec3 rt=normalize(cross(vRN,vec3(.3,.2,1.)));
    vec3 rT=normalize(vRT); vec3 sq=vR-rT*dot(vR,rT)*.94; float st=n3(sq*620.), s2=n3(sq*1500.); float str=mix(.5,st*.6+s2*.4,fine);
    alb*=mix(.45,1.5,str); N=normalize(N+B*(str-.5)*.75);
    vec3 T1=normalize(T+N*(-.10+.25*(str-.5))),T2=normalize(T+N*(.14+.25*(str-.5)));
    vec3 ls[3];ls[0]=L;ls[1]=r1d;ls[2]=r2d; vec3 lc[3];lc[0]=kc*sh;lc[1]=r1c;lc[2]=r2c;
    for(int i=0;i<3;i++){vec3 H=normalize(ls[i]+V);float nl=dot(N,ls[i]);float d=clamp(nl*.75+.25,0.,1.);
      float a=sqrt(max(0.,1.-pow(dot(T1,H),2.))),b=sqrt(max(0.,1.-pow(dot(T2,H),2.)));float vis=smoothstep(-.1,.35,nl);
      c+=lc[i]*(alb*d*.42+vis*(vec3(.030)*pow(a,130.)+alb*.55*pow(b,34.))*(.35+1.3*str));}
    c=c*mix(.35,1.,ao)+alb*up*ao*1.1; o=vec4(c,1);return; }
  if(uMat==1||uMat==4)alb=min(alb,vec3(.62));
  if(uMat==1){ // woven fire suit: quilting plus weave
    vec2 w=vec2(vR.x+vR.z*.6,vR.y)*900.; float we=(sin(w.x)*sin(w.y))*fine*.06; N=normalize(N+vec3(we,-we,0));
    alb*=.94+.12*n3(vR*90.); sheen=.9; ro+=.06*(n3(vR*40.)-.5);
  }
  if(uMat==0){ float po=n3(vR*900.)-.5; N=normalize(N+(vec3(n3(vR*900.+9.),n3(vR*900.+5.),n3(vR*900.+2.))-.5)*.10*fine); ro+=po*.10*fine; F0=.030; alb*=1.+.10*(n3(vR*32.)-.5); }
  float nl=dot(N,L); vec3 dif;
  if(uMat==0){ // cheap subsurface: red bleeds past the terminator and through thin parts
    vec3 w=vec3(.42,.20,.13); vec3 d=clamp((vec3(nl)+w)/((1.+w)*(1.+w)),0.,1.); vec3 ss=mix(vec3(sh),pow(vec3(sh),vec3(.55,1.,1.15)),.8); dif=d*ss*1.12;
    float tr=pow(clamp(dot(V,-normalize(r2d+N*.35)),0.,1.),3.)*smoothstep(.35,1.,ao); c+=alb*vec3(1.,.25,.12)*tr*.7;
    ao=mix(ao,1.,.12); alb*=mix(vec3(1.0,.70,.62),vec3(1),smoothstep(0.,.75,ao));
  } else dif=vec3(max(nl,0.))*sh;
  c+=alb*(dif*kc*.62+up*ao*1.05);
  c+=alb*(max(dot(N,r1d)*.8+.1,0.)*r1c+max(dot(N,r2d)*.8+.1,0.)*r2c)*.34*smoothstep(.15,.7,ao);
  float F=F0+(1.-F0)*pow(1.-nv,5.)*(1.-ro*.75);
  c+=F0*25.*.040*(ggx(N,V,L,ro)*kc*sh+ggx(N,V,r1d,ro)*r1c+ggx(N,V,r2d,ro)*r2c)*3.1416*.5;
  c+=F*env(reflect(-V,N),ro)*ao*(uMat==0?.55:.9);
  if(sheen>0.)c+=sheen*(alb*.75+.05)*pow(1.-nv,3.)*(up+.16*r1c*max(dot(N,r1d),0.)+.16*r2c*max(dot(N,r2d),0.))*ao;
  o=vec4(c,1);
}`;
export const quadVS = HEAD + `out vec2 uv; void main(){vec2 p=vec2(gl_VertexID==1?3.:-1.,gl_VertexID==2?3.:-1.);uv=p*.5+.5;gl_Position=vec4(p,.99999,1);}`;
// background and wet asphalt in one full-screen pass
export const worldFS = HEAD + NOISE + CIRCUIT + `
in vec2 uv; out vec4 o; uniform mat4 uIVP,uLVP; uniform vec3 uCam,uKey; uniform sampler2D uRefl; uniform sampler2DShadow uSh; uniform vec2 uRes; uniform vec4 uFeet[64]; uniform int uNF;
float ln(float v,float c,float w){float f=fwidth(v)*.8;return smoothstep(w+f,w-f,abs(v-c));}
void main(){
  vec4 a=uIVP*vec4(uv*2.-1.,1,1); vec3 rd=normalize(a.xyz/a.w-uCam);
  if(rd.y>-.0015){o=vec4(circuit(uCam,rd,0.),1);return;}
  float t=-uCam.y/rd.y; vec3 p=uCam+rd*t; vec2 q=p.xz;
  if(p.z<-11.5){o=vec4(circuit(uCam,rd,0.),1);return;}
  float far=smoothstep(4.,16.,t);
  float gr=mix(n2(q*190.)*.6+n2(q*420.)*.4,.5,far), pat=n2(q*1.3)*.6+n2(q*4.1)*.4;
  vec3 alb=vec3(.030,.031,.035)*(.55+.9*gr)*(.75+.5*pat);
  float wet=smoothstep(.36,.68,n2(q*vec2(.55,.9)+3.)*.7+n2(q*2.3)*.3);
  // painted grid slot and start line
  float wear=.62+.38*smoothstep(.25,.6,n2(q*34.)*.6+n2(q*9.)*.4), pa=0.;
  pa=max(pa,ln(p.z,1.02,.045)*step(abs(p.x),3.2)); pa=max(pa,ln(abs(p.x),3.2,.045)*step(p.z,1.02)*step(-.9,p.z));
  float ck=step(-2.25,p.z)*step(p.z,-1.45); vec2 cq=vec2(p.x,p.z+2.25)/.4; ck*=mod(floor(cq.x)+floor(cq.y),2.);
  alb=mix(alb,vec3(.50),max(pa,ck)*wear*.9);
  float tyre=exp(-pow((abs(abs(p.x-.3)-.85))*5.,2.))*.55*smoothstep(3.,-6.,p.z); alb*=1.-tyre;
  vec4 s4=uLVP*vec4(p,1); vec3 s=s4.xyz/s4.w*.5+.5; float sh=0.; if(all(greaterThan(s,vec3(0)))&&all(lessThan(s,vec3(1)))){float an=h1(gl_FragCoord.xy)*6.28;for(int i=0;i<16;i++){float f=float(i),l=sqrt((f+.5)/16.)*.006;sh+=texture(uSh,vec3(s.xy+l*vec2(cos(an+f*2.4),sin(an+f*2.4)),s.z-.001));}sh/=16.;}else sh=1.;
  float oc=1.; for(int i=0;i<uNF;i++){vec3 d=(p-uFeet[i].xyz)*vec3(1.,1.,.72); float dd=dot(d,d);if(dd<.09)oc*=1.-.72*exp(-dd*70.)*exp(-uFeet[i].w*9.);}
  float pool=exp(-dot(q*vec2(.30,.42),q*vec2(.30,.42)));
  vec3 L=normalize(uKey-p); vec3 c=alb*(vec3(2.9,2.7,2.4)*L.y*sh*(.35+.9*pool)+vec3(.30,.33,.42)*oc);
  // reflections: circuit plus dancers, broken up by the surface
  vec3 n=normalize(vec3((n2(q*26.)-.5)*.05+(gr-.5)*.05,1.,(n2(q*26.+9.)-.5)*.05+(gr-.5)*.05)); n=normalize(mix(n,vec3(0,1,0),wet*.8));
  float fr=.035+.965*pow(1.-max(dot(-rd,n),0.),5.); float k=mix(.35,1.,wet)*mix(1.,.8,max(pa,ck));
  vec3 r=reflect(rd,n); r.y=abs(r.y); vec3 re=circuit(p,r,mix(.55,.16,wet));
  vec2 su=gl_FragCoord.xy/uRes+n.xz*.35; vec4 m=vec4(0); float bl=mix(.011,.0028,wet);
  for(int i=0;i<10;i++){float f=float(i);float an=f*2.4+h1(gl_FragCoord.xy+3.)*6.28,l=sqrt((f+.5)/10.);m+=texture(uRefl,su+l*bl*vec2(cos(an),sin(an)*2.4));} m/=10.;
  re=mix(re,m.a>0.?m.rgb/m.a:re,m.a); c+=re*(fr*1.0+.075*wet+.02)*k*mix(.65,1.,oc);
  o=vec4(mix(c,vec3(.05,.04,.06),smoothstep(9.,26.,t)*.5),1);
}`;
export const brightFS = HEAD + `in vec2 uv;out vec4 o;uniform sampler2D uT;uniform vec2 uPx;uniform float uThr;
vec3 s(vec2 d){vec3 c=min(texture(uT,uv+d*uPx).rgb,vec3(12.));if(uThr>0.){float l=max(c.r,max(c.g,c.b));c*=max(l-uThr,0.)/max(l,1e-3);}return c;}
void main(){vec3 c=s(vec2(0))*4.+s(vec2(-1,-1))+s(vec2(1,-1))+s(vec2(-1,1))+s(vec2(1,1));o=vec4(c/8.,1);}`;
export const upFS = HEAD + `in vec2 uv;out vec4 o;uniform sampler2D uT;uniform vec2 uPx;
void main(){vec3 c=vec3(0);for(int x=-1;x<=1;x++)for(int y=-1;y<=1;y++)c+=texture(uT,uv+vec2(x,y)*uPx).rgb*float((2-abs(x))*(2-abs(y)));o=vec4(c/16.,1);}`;
export const finalFS = HEAD + NOISE + `in vec2 uv;out vec4 o;uniform sampler2D uT,uBl;uniform float uTime,uFlash;uniform vec2 uRes;
vec3 tone(vec3 x){x*=1.12;const mat3 a=mat3(.59719,.076,.0284,.35458,.90834,.13383,.04823,.01566,.83777);const mat3 b=mat3(1.60475,-.10208,-.00327,-.53108,1.10813,-.07276,-.07367,-.00605,1.07602);
 vec3 v=a*x;v=(v*(v+.0245786)-.000090537)/(v*(.983729*v+.432951)+.238081);return clamp(b*v,0.,1.);}
void main(){vec3 c=texture(uT,uv).rgb+texture(uBl,uv).rgb*.10;vec2 d=uv-.5;c*=1.-dot(d,d)*.75;c*=1.+uFlash*.5;
 c=pow(tone(c*1.35),vec3(1./2.2));c+=(h1(gl_FragCoord.xy+fract(uTime)*61.)-.5)*.014;o=vec4(c,1);}`;
export const confVS = HEAD + `uniform mat4 uVP;uniform float uT;out vec3 vC;out float vL;
float h(float n){return fract(sin(n*127.1)*43758.5453);}
void main(){float i=float(gl_InstanceID);vec2 q=vec2(gl_VertexID&1,gl_VertexID>>1)-.5;float sd=h(i+4.)<.5?-1.:1.;
 vec3 p=vec3(sd*(3.1+h(i)*.3),.3,-.9+h(i+9.)*.6);vec3 v=vec3(-sd*(.6+h(i+1.)*2.8),5.+h(i+2.)*3.6,(h(i+3.)-.35)*2.4);
 float t=max(uT-h(i+5.)*.25,0.),k=1.5;float e=(1.-exp(-k*t))/k;p+=v*e+vec3(0,-3.4/k,0)*(t-e);p.x+=.12*sin(t*3.+i);
 float a=t*(5.+h(i+6.)*8.)+i,b=t*(3.+h(i+7.)*6.);vec3 X=vec3(cos(a),sin(a)*cos(b),sin(a)*sin(b)),Y=vec3(-sin(a)*.3,cos(b),sin(b));
 p.y=max(p.y,.01);p+=(X*q.x*.035+Y*q.y*.055)*step(.001,uT);vL=.45+.9*abs(X.y);float c=h(i+8.);
 vC=c<.25?vec3(1.,.28,.01):c<.5?vec3(.9):c<.7?vec3(.75,.01,.02):c<.88?vec3(.02,.09,.5):vec3(1.,.6,.02);gl_Position=uVP*vec4(p,1);if(uT<=0.||uT>6.)gl_Position=vec4(2,2,2,1);}`;
// Handfuls of confetti thrown in the grandstand: ten throwers, each at its own pace and from a new random seat every time.
export const crowdVS = HEAD + `uniform mat4 uVP;uniform float uT,uW;out vec3 vC;out float vL;
float h(float n){return fract(sin(n*127.1)*43758.5453);}
void main(){float i=float(gl_InstanceID),s=floor(i/80.);vec2 q=vec2(gl_VertexID&1,gl_VertexID>>1)-.5;
 float T=5.5+4.*h(s+.3),c=uT/T+h(s+.7),n=mod(floor(c),997.)+s*13.37,t=fract(c)*T-h(i+5.)*.18,life=3.4+1.4*h(i+2.);
 vec3 p=vec3((h(n+.1)*2.-1.)*uW,1.3+2.*h(n+.2),-16.7),v=vec3((h(i)-.5)*3.6,1.8+h(i+1.)*2.8,h(i+3.)*2.2);
 float k=1.9,e=(1.-exp(-k*t))/k;p+=v*e+vec3(0,-2.3/k,0)*(t-e);p.x+=.10*sin(t*2.6+i);
 float a=t*(4.+h(i+6.)*7.)+i,b=t*(3.+h(i+7.)*5.);vec3 X=vec3(cos(a),sin(a)*cos(b),sin(a)*sin(b)),Y=vec3(-sin(a)*.3,cos(b),sin(b));
 p+=(X*q.x*.075+Y*q.y*.115)*smoothstep(life,life-.6,t);vL=.22+.55*abs(X.y);float r=h(i+8.);
 vC=r<.25?vec3(1.,.28,.01):r<.5?vec3(.9):r<.7?vec3(.75,.01,.02):r<.88?vec3(.02,.09,.5):vec3(1.,.6,.02);
 gl_Position=uVP*vec4(p,1);if(t<=0.||t>life||p.y<1.05||h(n+.5)<.2)gl_Position=vec4(2,2,2,1);}`;
export const confFS = HEAD + `in vec3 vC;in float vL;out vec4 o;void main(){o=vec4(vC*vL,1);}`;
