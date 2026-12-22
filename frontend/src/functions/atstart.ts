import { apiGetAllHosts, apiScanStatus } from "./api";
import { allHosts, editNames, setAllHosts, setApiError, setBkpHosts, setHostsLoaded, setIfaces } from "./exports";
import { filterAtStart, filterFunc } from "./filter";
import { sortAtStart } from "./sort";

export function runAtStart() {
  getHosts();
  filterFunc("ID", 0); // reset filter

  setInterval(() => {
    if (!editNames()) getHosts(); // it would replace the box being typed in
  }, 60000); // 60000 ms = 1 minute
}

export async function getHosts() {
  let hosts;
  try {
    [hosts] = await Promise.all([apiGetAllHosts(), apiScanStatus()]); // also sets scanError and serverNow
  } catch {
    return; // the warning is up, keep showing what we have
  }
  setApiError(false);

  if (hosts !== null) {
    setHostsLoaded(true);
    setAllHosts(hosts);
    setBkpHosts(hosts);

    listIfaces();
    sortAtStart();
    filterAtStart();
  }
}

function listIfaces() {

  let ifaces:string[] = [];

  for (let host of allHosts) {
    if (!ifaces.includes(host.Iface)) {
      ifaces.push(host.Iface);
    }
  }

  setIfaces(ifaces);
}