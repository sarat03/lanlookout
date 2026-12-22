import { createSignal, For, Show } from "solid-js";
import { useNavigate } from "@solidjs/router";
import { apiLink, apiUnlink } from "../../functions/api";
import { getHosts } from "../../functions/atstart";
import { bkpHosts, Host, isPrivateMac, macsOf } from "../../functions/exports";

// One device, several MAC addresses (iPhones and Androids change their private one).
function LinkCard(_props: { host: Host, onChange: () => void }) {

  const navigate = useNavigate();
  const [into, setInto] = createSignal(0);
  const others = () => bkpHosts().filter(h => h.ID !== _props.host.ID)
    .sort((a, b) => (a.Name || a.IP).localeCompare(b.Name || b.IP, undefined, { numeric: true }));
  const label = (h: Host) => (h.Name || "Unnamed device") + " (" + (h.IP || h.Mac) + ")";

  const link = async () => {
    await apiLink(_props.host.ID, into());
    await getHosts();
    navigate("/host/" + into(), { replace: true });
    setInto(0);
  };

  const unlink = async (mac: string) => {
    await apiUnlink(_props.host.ID, mac);
    getHosts();
    _props.onChange();
  };

  return (
    <section class="wy-card" aria-label="Addresses">
      <h2>MAC addresses</h2>
      <ul class="wy-devrows" style={{ padding: 0 }}>
        <For each={macsOf(_props.host)}>{(mac) =>
          <li style={{ "flex-wrap": "wrap" }}>
            <span class="wy-mono">{mac}</span>
            <Show when={mac === _props.host.Mac && macsOf(_props.host).length > 1}><span class="wy-pill good">current</span></Show>
            <Show when={isPrivateMac(mac)}><span class="wy-pill">private</span></Show>
            <Show when={macsOf(_props.host).length > 1}>
              <button type="button" class="wy-btn" style={{ "margin-left": "auto" }} onClick={() => unlink(mac)} aria-label={"Unlink " + mac}>Unlink</button>
            </Show>
          </li>
        }</For>
      </ul>
      <Show when={isPrivateMac(_props.host.Mac)}>
        <div class="wy-sub">A private address is made up by the device and can change. On an iPhone, set Private Wi-Fi Address to Fixed for your network to keep it.</div>
      </Show>
      <Show when={others().length}>
        <div class="wy-label">
          <label for="linkinto">This is the same device as</label>
          <select id="linkinto" class="wy-input" onChange={e => setInto(+e.currentTarget.value)}>
            <option value="0">Pick a device</option>
            <For each={others()}>{(h) => <option value={h.ID}>{label(h)}</option>}</For>
          </select>
          <Show when={into()}>
            <span>The picked device keeps its name, owner, tags, Known setting and history, and gets this address. This entry goes away.</span>
            <button type="button" class="wy-btn primary" style={{ "align-self": "flex-start" }} onClick={link}>Link devices</button>
          </Show>
        </div>
      </Show>
    </section>
  )
}

export default LinkCard
