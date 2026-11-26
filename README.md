# CDP health probe

Check WebSocket readiness, Chrome's browser-level command handling and execution in an isolated tab. Run it when a remote browser accepts a connection but opening or operating a tab fails.

```sh
go install github.com/laotoutou/cdp-health-probe/cmd/cdp-health@latest
cdp-health
```

Set `CDP_WS_URL` in your environment before running the command. The URL must identify the browser, rather than an individual page. Store authenticated URLs in your secret manager.

The command exits with status 0 after all three checks pass. A failed check identifies the phase and leaves the uncompleted durations at zero. It does not print the endpoint or the server's error text.

The probe uses a disposable browser context and evaluates `1 + 1` in an empty tab. It does not test external website navigation, read existing tabs or exercise a signed-in profile.

Use package `cdphealth` to run the same check with a caller-supplied Go context.
