import{a2 as y,aa as v,ab as m,o as d,ac as H,f as u,S as I,b,s as D,d as g,O as h,F as M,t as x}from"./index.js";async function w(e,r){let t=[];return r===""?t=await y(e):t=await v(e,r),t!=null?(t.sort((s,o)=>s.Date<o.Date?1:-1),t):[]}var F=x("<i>");function C(e){const[r,t]=m([]);let s,o=!1;return d(async()=>{const a=await w(e.mac,e.date);t(a),!o&&(s=setInterval(async()=>{const i=await w(e.mac,e.date);t(i)},6e4))}),H(()=>{o=!0,clearInterval(s)}),u(M,{each:r,children:(a,i)=>u(I,{get when(){return i()<h()},get children(){var c=F();return b(n=>{var l="Date:"+a.Date+`
Iface:`+a.Iface+`
IP:`+a.IP+`
Known:`+a.Known,f=a.Now===0?"my-box-off":"my-box-on";return l!==n.e&&D(c,"title",n.e=l),f!==n.t&&g(c,n.t=f),n},{e:void 0,t:void 0}),c}})})}export{C as M};
