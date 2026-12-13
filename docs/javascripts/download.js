const operatingSystemSelect = document.querySelector("#operating-system");
const architectureSelect = document.querySelector("#architecture");
const downloadStatus = document.querySelector("#download-status");
const downloadLink = document.querySelector("#download-link");
const terminalToolSelect = document.querySelector("#terminal-tool");
const terminalStatus = document.querySelector("#terminal-status");
const terminalCommand = document.querySelector("#terminal-command");
const copyButton = document.querySelector("#copy-command");
const releaseDownloadBase = "https://github.com/EErikas/CompoCD/releases/latest/download";

if (
  operatingSystemSelect &&
  architectureSelect &&
  downloadStatus &&
  downloadLink &&
  terminalToolSelect &&
  terminalStatus &&
  terminalCommand &&
  copyButton
) {
  function detectOperatingSystem() {
    const platform = navigator.userAgentData?.platform || navigator.platform || "";
    const userAgent = navigator.userAgent || "";

    if (/mac/i.test(platform) || /macintosh|mac os/i.test(userAgent)) {
      return "darwin";
    }
    if (/android/i.test(platform) || /android/i.test(userAgent)) {
      return "";
    }
    if (/linux/i.test(platform) || /linux/i.test(userAgent)) {
      return "linux";
    }
    return "";
  }

  async function detectArchitecture() {
    if (!navigator.userAgentData?.getHighEntropyValues) {
      return "";
    }

    try {
      const hints = await navigator.userAgentData.getHighEntropyValues(["architecture", "bitness"]);
      const architecture = (hints.architecture || "").toLowerCase();

      if ((architecture === "x86" || architecture === "x86_64") && hints.bitness === "64") {
        return "amd64";
      }
      if ((architecture === "arm" || architecture === "arm64") && hints.bitness === "64") {
        return "arm64";
      }
    } catch (error) {
      console.warn("Could not read architecture from browser hints.", error);
    }

    return "";
  }

  function selectedAsset() {
    const operatingSystem = operatingSystemSelect.value;
    const architecture = architectureSelect.value;

    if (!["linux", "darwin"].includes(operatingSystem) || !["amd64", "arm64"].includes(architecture)) {
      return "";
    }
    return `compocd-${operatingSystem}-${architecture}`;
  }

  function updateDownloads() {
    const asset = selectedAsset();
    downloadLink.hidden = true;
    downloadLink.removeAttribute("href");
    copyButton.disabled = true;

    if (!asset) {
      downloadStatus.textContent = "Select an operating system and architecture.";
      terminalCommand.textContent = "Choose your platform above.";
      terminalStatus.textContent = "Select an operating system and architecture above to generate a command.";
      return;
    }

    const url = `${releaseDownloadBase}/${asset}`;
    downloadLink.href = url;
    downloadLink.textContent = `Download ${asset}`;
    downloadLink.hidden = false;
    downloadStatus.textContent = "Ready. Confirm the OS and architecture are correct before downloading.";

    terminalCommand.textContent = terminalToolSelect.value === "wget"
      ? `wget "${url}" -O compocd`
      : `curl -fL "${url}" -o compocd`;
    terminalStatus.textContent = "Copy and run this command in your terminal.";
    copyButton.disabled = false;
  }

  async function copyCommand() {
    if (copyButton.disabled) {
      return;
    }

    try {
      if (!navigator.clipboard?.writeText) {
        throw new Error("Clipboard access is unavailable in this browser.");
      }
      await navigator.clipboard.writeText(terminalCommand.textContent);
      terminalStatus.textContent = "Command copied to clipboard.";
    } catch (error) {
      console.warn("Could not copy the download command.", error);
      terminalStatus.textContent = "Could not access the clipboard. Select and copy the command manually.";
    }
  }

  operatingSystemSelect.value = detectOperatingSystem();
  operatingSystemSelect.addEventListener("change", updateDownloads);
  architectureSelect.addEventListener("change", updateDownloads);
  terminalToolSelect.addEventListener("change", updateDownloads);
  copyButton.addEventListener("click", copyCommand);

  detectArchitecture().then((architecture) => {
    architectureSelect.value = architecture;
    updateDownloads();
  });

  updateDownloads();
}
