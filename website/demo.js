const get = (s) => document.querySelector(s),
  input = get("input"),
  log = get(".log"),
  caption = get("figcaption");
let proposed = false,
  index = 0;
const historyList = [];
function run(raw, remember = true) {
  const cmd = raw
    .trim()
    .replace(/^(?:thingstead-forge|tforge)\s+/i, "")
    .replace(/\s+/g, " ")
    .toLowerCase();
  if (!cmd) return run("help", false);
  if (remember) {
    historyList.push(cmd);
    if (historyList.length > 50) historyList.shift();
    index = historyList.length;
  }
  input.value = "";
  const show = (mode, message, detail, label) => {
    if (mode) document.body.dataset.mode = mode;
    if (label) caption.textContent = label;
    log.replaceChildren(
      ...["$ " + raw.trim(), message, detail].map((s) => {
        const el = document.createElement("div");
        el.textContent = s;
        return el;
      }),
    );
  };
  switch (cmd) {
    case "reset":
      reset();
      break;
    case "discover":
      show(
        "discover",
        "2 repositories · 1 dependency",
        "Select a tower to inspect its role.",
        "01 / Workspace · two repositories",
      );
      break;
    case "explain":
    case "explain git-shelf":
      show(
        "explain",
        "git-shelf → homebrew-tap",
        "The formula downloads the release archive.",
        "02 / Distribution · one downstream consumer",
      );
      break;
    case "inspect git-shelf":
      show(
        "source",
        "Producer · git-shelf",
        proposed
          ? "Proposed archive: shelf.tar.gz."
          : "Releases git-shelf.tar.gz for distribution.",
        "Source / Git Shelf",
      );
      break;
    case "inspect homebrew-tap":
    case "explain homebrew-tap":
      show(
        "consumer",
        "Consumer · homebrew-tap",
        "Formula/git-shelf.rb names git-shelf.tar.gz.",
        "Evidence / Formula/git-shelf.rb",
      );
      break;
    case "plan rename":
    case 'plan "rename release archives"':
    case "plan rename release archives":
      proposed = true;
      document.body.dataset.proposed = "true";
      show(
        "plan",
        "Proposed · git-shelf.tar.gz → shelf.tar.gz",
        "Update the formula too. Run verify to check.",
        "03 / Proposed change · tap needs review",
      );
      break;
    case "verify":
      if (proposed)
        show(
          "verify",
          "Blocked · archive name mismatch",
          "Formula still requests git-shelf.tar.gz. Try reset.",
          "04 / Stale reference · release paused",
        );
      else
        show(
          "explain",
          "Archive reference matches",
          "Installation unknown. No install test was run.",
          "Verification / Reference checked only",
        );
      break;
    case "help":
      show(
        null,
        "discover · explain git-shelf · plan rename",
        "verify · reset · inspect git-shelf · inspect homebrew-tap",
      );
      break;
    default:
      show(null, "Unknown demo command", "Type help for supported commands.");
  }
}
function reset() {
  proposed = false;
  delete document.body.dataset.proposed;
  historyList.length = 0;
  index = 0;
  run("thingstead-forge explain git-shelf", false);
}
get("form").onsubmit = (e) => {
  e.preventDefault();
  run(input.value);
};
get("#reset").onclick = reset;
input.onkeydown = (e) => {
  if (["ArrowUp", "ArrowDown"].includes(e.key)) {
    e.preventDefault();
    index = Math.max(
      0,
      Math.min(historyList.length, index + (e.key === "ArrowUp" ? -1 : 1)),
    );
    input.value = historyList[index] || "";
  }
};
document
  .querySelectorAll("[data-cmd]")
  .forEach((b) => (b.onclick = () => run(b.dataset.cmd)));
for (const [id, name] of [
  ["source", "git-shelf"],
  ["consumer", "homebrew-tap"],
]) {
  const g = get("#" + id);
  g.onclick = () => run("inspect " + name);
  g.onkeydown = (e) => {
    if (["Enter", " "].includes(e.key)) {
      e.preventDefault();
      g.onclick();
    }
  };
}
reset();
