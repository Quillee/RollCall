import { render } from "solid-js/web"
import { Route, Router } from "@solidjs/router"
import { App } from "./App"
import { Home } from "./routes/Home"
import "./design-system/theme.css"
import ComponentViewer from "./routes/ComponentViewer"

const root = document.getElementById("root")
if (!root) {
  throw new Error("#root element not found")
}

render(
  () => (
    <Router root={App}>
      <Route path="/" component={Home} />
      <Route path="/tmp/viewer" component={ComponentViewer} />
    </Router>
  ),
  root,
)
