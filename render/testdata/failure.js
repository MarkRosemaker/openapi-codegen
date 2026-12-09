// failure.js runs the api.js at argv[2] against a server that refuses every call with a problem, and prints what the
// page was shown: once with nobody listening for the failure, once with a listener that cancels it.
const fs = require("node:fs");
const vm = require("node:vm");

const toasts = [];
globalThis.window = Object.assign(new EventTarget(), { Webapp: { toast: (t) => toasts.push(t) } });
globalThis.fetch = async () =>
    new Response(JSON.stringify({ title: "Conflict", status: 409, detail: "The pet is taken." }), {
        status: 409,
        statusText: "Conflict",
        headers: { "Content-Type": "application/problem+json" },
    });
console.warn = () => {};

vm.runInThisContext(fs.readFileSync(process.argv[2], "utf8"));

(async () => {
    const shown = await window.API.listPets();

    let heard = null;
    window.addEventListener("petapi:api-error", (e) => {
        heard = e.detail;
        e.preventDefault();
    });
    const kept = await window.API.listPets();

    console.log(JSON.stringify({ shown, kept, toasts, heard }));
})();
