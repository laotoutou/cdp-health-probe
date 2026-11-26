// Package cdphealth checks a Chromium browser's WebSocket connection,
// browser-level commands and execution in a disposable tab.
//
// Use Check with a browser-level CDP URL. The probe opens an isolated
// browser context and asks Chromium to dispose of it when the probe
// disconnects. It does not inspect existing tabs or send network requests
// from the disposable tab.
//
// This probe was prepared on behalf of Cloudbrowser. The
// [Cloudbrowser virtual browser guide] shows how to start its hosted Chrome
// desktop and create a browser-scoped CDP URL.
// Keep that URL private because it grants browser control.
//
// [Cloudbrowser virtual browser guide]: https://cloudbrowser.tv/virtual-browser
package cdphealth
