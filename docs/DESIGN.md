# PortGlass interface

PortGlass uses a native MyGo title bar and two resizable panes. The capture target and session state stay visible while the user moves between requests.

## Layout

- The 56-point title bar holds the port field, interface selector and start or stop action in a centered glass capsule. Sample data, export and appearance controls sit at the right. Authorization and capture errors appear directly below the controls.
- The stream pane groups search, protocol counts and a newest-first list. Each exchange has a method, path and status on the first line, then its endpoint, timestamp and duration or byte count. The inspector follows the visible selection as filters change.
- The divider supports dragging and arrow keys. Its default position is 360 points in wide windows and 320 in compact windows. The user's choice is saved between sessions, bounded to 270–520 points.
- The inspector shows the full endpoints, status, time and size above the payload. Direction, format and copy controls share a toolbar. When the inspector is narrower than 560 points, the direction control gets its own row.
- Body, Raw and Hex use a selectable, searchable editor. Headers shows selectable field names and values in the order stored with the exchange. Repeated names have individual rows. Command-F filters the table and Copy includes the complete headers for the selected direction.
- The footer reports the session's record and packet counts, kernel drops and history evictions. Demo sessions are explicitly labeled.

## Appearance

The porcelain and graphite palettes use opaque surfaces for traffic and code. The capture capsule samples the window backdrop through MyGo Glass. Increase Contrast and Reduce Transparency select solid controls. The app uses MyGo's keyboard focus, accessibility labels and reduced-motion preferences.

Method and status badges carry text as well as color. The active row also has a leading selection bar. Muted metadata uses a monospaced font to keep timestamps and sizes aligned.

## Verification

`TestVisualLayouts` renders 1380 × 860 and 1100 × 680 windows in both appearances. The interaction tests cover search, protocol selection, direction and format switching, header filtering and copying, focus, splitter bounds, layout persistence and high contrast.

## GitHub references

- [MyGo Glass](https://github.com/egoist/mygo/blob/v0.7.2/docs/plugins/glass.md): the implementation actually used. The material draws blur, lens refraction and a lit rim through MyGo shaders. macOS uses Metal; the headless screenshot renderer has a CPU path. This is MyGo's reproduction of the material, not an invocation of SwiftUI `glassEffect`.
- [kean/Pulse](https://github.com/kean/Pulse): reference for the network inspector's separation of capture/navigation, request selection and readable details. No source or images were copied into the application.
- [SohrabZ/swiftui-macos-app](https://github.com/SohrabZ/swiftui-macos-app): reference for light/dark shell consistency and limiting glass to interface chrome. Its screenshots and documentation were inspected; no source or images were copied into the application.
- [Lucide](https://github.com/lucide-icons/lucide): embedded icon assets, pinned to the commit documented in THIRD_PARTY.md.
