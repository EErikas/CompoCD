# Download CompoCD

CompoCD keeps Docker Compose applications on a server in sync with a Git repository. Choose a build below, then see the [installation guide](installation.md) to get started.

<section class="download-card" aria-labelledby="download-heading">
  <h2 id="download-heading">Download a binary</h2>
  <div class="selectors">
    <label for="operating-system">Operating system</label>
    <select id="operating-system" name="operating-system">
      <option value="">Select an operating system</option>
      <option value="linux">Linux</option>
      <option value="darwin">macOS</option>
    </select>

    <label for="architecture">Architecture</label>
    <select id="architecture" name="architecture">
      <option value="">Select an architecture</option>
      <option value="amd64">amd64 (Intel/AMD 64-bit)</option>
      <option value="arm64">arm64 (64-bit ARM)</option>
    </select>
  </div>
  <p id="download-status" role="status" aria-live="polite">Detecting your platform…</p>
  <a id="download-link" class="download-button" hidden>Download CompoCD</a>
  <p class="note">Architecture detection depends on browser support. Check the selection before downloading.</p>
</section>

<section class="download-card" aria-labelledby="linux-packages-heading">
  <h2 id="linux-packages-heading">Linux packages</h2>
  <p>Download a package for your Linux distribution and architecture, or <a href="package-repositories/">configure the package repositories</a> for package-manager updates:</p>
  <ul>
    <li>
      Debian / Ubuntu (.deb):
      <a href="https://github.com/EErikas/CompoCD/releases/latest/download/compocd-linux-amd64.deb">amd64</a>
      ·
      <a href="https://github.com/EErikas/CompoCD/releases/latest/download/compocd-linux-arm64.deb">arm64</a>
    </li>
    <li>
      RPM-based distributions (.rpm):
      <a href="https://github.com/EErikas/CompoCD/releases/latest/download/compocd-linux-amd64.rpm">amd64</a>
      ·
      <a href="https://github.com/EErikas/CompoCD/releases/latest/download/compocd-linux-arm64.rpm">arm64</a>
    </li>
    <li>
      Alpine Linux (.apk):
      <a href="https://github.com/EErikas/CompoCD/releases/latest/download/compocd-linux-amd64.apk">amd64</a>
      ·
      <a href="https://github.com/EErikas/CompoCD/releases/latest/download/compocd-linux-arm64.apk">arm64</a>
    </li>
  </ul>
  <p class="note">Alpine packages are unsigned; installing a downloaded package may require allowing untrusted packages.</p>
</section>

<section class="terminal" aria-labelledby="terminal-heading">
  <h2 id="terminal-heading">Download from a terminal</h2>
  <p>The OS and architecture selections above are reused here.</p>
  <div class="selectors">
    <label for="terminal-tool">Download tool</label>
    <select id="terminal-tool" name="terminal-tool">
      <option value="curl">curl</option>
      <option value="wget">wget</option>
    </select>
  </div>
  <div class="terminal-command">
    <pre><code id="terminal-command">Choose your platform above.</code></pre>
    <button id="copy-command" class="download-button" type="button" disabled>Copy command</button>
  </div>
  <p id="terminal-status" role="status" aria-live="polite">Select an operating system and architecture above to generate a command.</p>
</section>

<p class="note">CompoCD binaries are built for Linux and macOS on amd64 and arm64. Browse [all releases](https://github.com/EErikas/CompoCD/releases) or view the [source code](https://github.com/EErikas/CompoCD).</p>
