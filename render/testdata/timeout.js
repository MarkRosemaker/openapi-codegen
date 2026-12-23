// timeout.js runs the api.js at argv[2] against a server that answers some calls only after the client gave up on
// them, with timers that fire at once, and prints what came back and what the page was shown: a read that timed out
// once, then answered, and one that timed out twice.
const fs = require("node:fs");
const vm = require("node:vm");

const toasts = [];
globalThis.window = Object.assign(new EventTarget(), { Webapp: { toast: (t) => toasts.push(t) } });
globalThis.setTimeout = (fn) => { Promise.resolve().then(fn); return 0; };
globalThis.clearTimeout = () => {};

let answers = []; // for each call in turn, whether it is answered or left to time out
let calls = 0;
globalThis.fetch = (url, { signal }) => {
    calls++;
    if (answers.shift()) {
        return Promise.resolve(new Response(JSON.stringify([{ id: 1, name: "Rex" }]), { headers: { "Content-Type": "application/json" } }));
    }
    return new Promise((_, reject) => signal.addEventListener("abort", () => reject(new DOMException("aborted", "AbortError"))));
};
console.warn = () => {};
console.error = () => {};

vm.runInThisContext(fs.readFileSync(process.argv[2], "utf8"));

(async () => {
    answers = [false, true];
    const once = await window.API.listPets();
    const onceCalls = calls;
    const onceToasts = toasts.length;

    calls = 0;
    answers = [false, false, true];
    const twice = await window.API.listPets();

    console.log(JSON.stringify({ once, onceCalls, onceToasts, twice, twiceCalls: calls, toasts }));
})();
