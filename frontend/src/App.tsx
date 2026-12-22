import { lazy, onMount, Show } from 'solid-js';
import { Router, Route } from "@solidjs/router";
import './App.css';
import { runAtStart } from './functions/atstart';
import { apiError, scanError } from './functions/exports';

import Body from './pages/Body';
import Header from './components/Header';

function App() {

  onMount(() => {
    runAtStart();
  });

  const Config = lazy(() => import("./pages/Config"));
  const Home = lazy(() => import("./pages/Home"));
  const History = lazy(() => import("./pages/History"));
  const HostPage = lazy(() => import("./pages/HostPage"));
  const Internet = lazy(() => import("./pages/Internet"));
  const Security = lazy(() => import("./pages/Security"));

  return (
    <div class="wy-app">
      <Router root={(props) => <><Header></Header><main class="wy-main">
        <Show when={apiError()}>
          <div class="wy-alert" role="alert">Something didn't load or save. What you see may be out of date; retrying every minute.</div>
        </Show>
        <Show when={scanError()}>
          <div class="wy-alert" role="alert">Last scan failed, so some devices may be out of date. {scanError()}</div>
        </Show>
        {props.children}
      </main></>}>
          <Route path="/" component={Home}/>
          <Route path="/hosts" component={Body}/>
          <Route path="/config" component={Config}/>
          <Route path="/home" component={Home}/>
          <Route path="/history" component={History}/>
          <Route path="/host/:id" component={HostPage}/>
          <Route path="/internet" component={Internet}/>
          <Route path="/security" component={Security}/>
      </Router>
    </div>
  )
}

export default App
