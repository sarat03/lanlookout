import { setApiError, setScanError, setServerNow } from "./exports";

export const apiPath = 'http://0.0.0.0:8840';

// Every API call goes through here: the header tells the server it's this app and not
// another website (see sameSiteOnly in backend/internal/api/security.go).
export const call = (url: string, init: RequestInit = {}) =>
  fetch(url, { ...init, headers: { ...init.headers, "X-LanLookout": "1" } });

// Any failure also raises the warning on top of the page, see App.tsx.
const ok = async (url: string, init?: RequestInit) => {
  try {
    const res = await call(url, init);
    if (!res.ok) throw new Error(res.status + " " + res.statusText);
    return res;
  } catch (e) {
    setApiError(true);
    throw e;
  }
};
const json = async (url: string) => (await ok(url)).json();

export const apiGetAllHosts = async () => {
  const url = apiPath+'/api/all';
  const hosts = await json(url);

  return hosts;
};

export const apiGetIfaces = async (): Promise<string[]> => {
  return await json(apiPath+'/api/ifaces');
};

export const apiGetConfig = async () => {

  const url = apiPath+'/api/config';
  const res = await json(url);

  return res;
};

export const apiGetVersion = async () => {

  const url = apiPath+'/api/version';
  const res = await json(url);

  return res;
};

// Resolves to the error text, "" = sent
export const apiTestNotify = async () => {

  const res = await call(apiPath+'/api/notify_test');
  return res.ok ? "" : await res.json() as string;
};

export const apiGetHost = async (id:string) => {

  const res = await call(apiPath+'/api/host/'+id);
  if (!res.ok) throw new Error(res.statusText); // the page shows it, no warning on top
  return await res.json();
};

export const apiDelHost = async (id:number) => {

  const url = apiPath+'/api/host/del/'+id;
  const res = await json(url);

  return res;
};

export const apiPortScan = async (ip:string, port:number) => {

  const url = apiPath+'/api/port/'+ip+'/'+port;
  const res = await json(url);

  return res;
};

export const apiGetHistory = async (mac:string) => {
  const url = apiPath+'/api/history/'+mac+'/?num=210';
  const hosts = await json(url);

  return hosts;
};

export const apiGetHistoryByDate = async (mac:string, date: string) => {
  const url = apiPath+'/api/history/'+mac+'/'+date;
  const hosts = await json(url);

  return hosts;
};

export const apiWOL = async (mac:string) => {

  const url = apiPath+'/api/wol/'+mac;
  const res = await json(url);

  return res;
};
export const apiAddHost = async (mac:string, name:string, ip:string) => {

  const q = new URLSearchParams({ name, ip });
  const url = apiPath+'/api/host/add/'+encodeURIComponent(mac)+'?'+q;
  const res = await json(url);

  return res;
};

export const apiRescan = async () => {

  const url = apiPath+'/api/rescan';
  await ok(url);
};

export const apiScanStatus = async () => {

  const url = apiPath+'/api/scan_status';
  const res = await json(url);

  setScanError(res.Error || "");
  setServerNow(res.Now || "");
  return res.LastScan as string;
};

export const apiGetEvents = async (num: number) => {

  const url = apiPath+'/api/events?num='+num;
  const res = await json(url);

  return res;
};

export const apiHostMeta = async (id:number, meta: { name?: string, known?: number, watch?: number, type?: string, tags?: string, owner?: string }) => {

  const q = new URLSearchParams(Object.entries(meta).map(([k, v]) => [k, String(v)]));
  const url = apiPath+'/api/host/meta/'+id+'?'+q;
  const res = await json(url);

  return res;
};

export const apiSaveMemberOrder = async (names: string[]) => {
  await ok(apiPath+'/api/config_members/', { method: "POST", body: new URLSearchParams({ order: names.join(",") }) });
};

export const apiKnownAll = async () => {

  const url = apiPath+'/api/known/all';
  const res = await json(url);

  return res;
};

const getJSON = (path: string) => json(apiPath + path);

export const apiNetStatus = () => getJSON('/api/net/status');
export const apiNetStats = (hours: number) => getJSON('/api/net/stats?hours=' + hours);
export const apiSpeedTest = async () => {
  const res = await call(apiPath + '/api/net/speedtest');
  const body = await res.json();
  if (!res.ok) throw new Error(body);
  return body;
};
export const apiSecurity = () => getJSON('/api/security');
export const apiSecurityScan = () => getJSON('/api/security/scan');
export const apiDNSTop = (ip: string, days: number) => getJSON('/api/dns/' + encodeURIComponent(ip) + '?days=' + days);

export interface Suggestion { ID: number; Into: number; Name: string; IntoName: string; Mac: string; Reasons: string[]; }
export const apiLinks = (): Promise<Suggestion[]> => getJSON('/api/links');
export const apiLink = (id: number, into: number) => getJSON('/api/host/link/' + id + '/' + into);
export const apiNoLink = (id: number, into: number) => getJSON('/api/host/nolink/' + id + '/' + into);
export const apiUnlink = (id: number, mac: string) => getJSON('/api/host/unlink/' + id + '/' + mac);
