import { createResource, createSignal, For } from "solid-js";
import { apiLink, apiLinks, apiNoLink, Suggestion } from "../../functions/api";
import { getHosts } from "../../functions/atstart";
import { safe } from "../../functions/exports";

// Phones that came back under a new private MAC address. The user decides.
function LinkSuggestions() {

  const [links, { refetch }] = createResource(apiLinks);
  const [busy, setBusy] = createSignal(false);

  const answer = async (s: Suggestion, same: boolean) => {
    setBusy(true);
    try {
      await (same ? apiLink(s.ID, s.Into) : apiNoLink(s.ID, s.Into));
      await refetch();
      if (same) getHosts();
    } finally {
      setBusy(false);
    }
  };

  return (
    <For each={safe(links)}>{(s) =>
      <div class="wy-bar" role="group" aria-label={"Is " + s.Name + " the same device as " + s.IntoName + "?"}>
        <div style={{ flex: "1 1 280px" }}>
          <div>Is <a class="wy-link" href={"/host/" + s.ID}>{s.Name}</a> <span class="wy-muted wy-mono">{s.Mac}</span> the same device as <a class="wy-link" href={"/host/" + s.Into}>{s.IntoName}</a>?</div>
          <div class="wy-sub">{s.Reasons.join(", ")}. Names can be faked, so link it only if you recognise it.</div>
        </div>
        <button type="button" class="wy-btn" disabled={busy()} onClick={() => answer(s, false)}>Not the same</button>
        <button type="button" class="wy-btn primary" disabled={busy()} onClick={() => answer(s, true)}>Same device</button>
      </div>
    }</For>
  )
}

export default LinkSuggestions
