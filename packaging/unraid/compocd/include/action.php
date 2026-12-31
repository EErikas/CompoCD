<?php
/* Backend for the CompoCD page on the Docker tab.
 * Unraid's webGui validates the csrf_token on every POST before this runs.
 */
$plugin  = 'compocd';
$plugdir = "/boot/config/plugins/$plugin";
$rc      = '/etc/rc.d/rc.compocd';
$bin     = '/usr/local/bin/compocd';

header('Content-Type: application/json');

function respond($ok, $message, $extra = []) {
  echo json_encode(array_merge(['ok' => $ok, 'message' => $message], $extra));
  exit;
}

function rc($cmd) {
  global $rc;
  exec("$rc " . escapeshellarg($cmd) . ' 2>&1', $output, $code);
  return [$code === 0, implode("\n", $output)];
}

function settings() {
  global $plugdir;
  $cfg = @parse_ini_file("$plugdir/compocd.cfg") ?: [];
  return [
    'service'  => ($cfg['SERVICE'] ?? 'disable') === 'enable' ? 'enable' : 'disable',
    'data_dir' => $cfg['DATA_DIR'] ?? '/mnt/user/appdata/compocd',
  ];
}

// Stack names from compocd.lock (JSON).
function managed_stacks() {
  $lock = @file_get_contents(settings()['data_dir'] . '/compocd.lock');
  $data = $lock === false ? null : json_decode($lock, true);
  return is_array($data) ? array_values(array_filter($data['stacks'] ?? [], 'is_string')) : [];
}

function pid_alive($pidfile) {
  $pid = (int)@file_get_contents($pidfile);
  return $pid > 0 && is_dir("/proc/$pid");
}

function status() {
  $running = pid_alive('/var/run/compocd.pid');
  $job = '';
  if (pid_alive('/var/run/compocd-job.pid')) {
    $job = trim(@file_get_contents('/var/run/compocd-job.name') ?: 'job');
  }
  return ['running' => $running, 'job' => $job, 'stacks' => managed_stacks()];
}

// Validate YAML with "compocd validate" before it reaches the flash drive.
function validate_config($config) {
  global $bin;
  $tmp = tempnam('/tmp', 'compocd-');
  file_put_contents($tmp, $config);
  exec("$bin validate --config " . escapeshellarg($tmp) . ' 2>&1', $output, $code);
  unlink($tmp);
  return [$code === 0, implode("\n", $output)];
}

if ($_SERVER['REQUEST_METHOD'] !== 'POST') {
  http_response_code(405);
  respond(false, 'POST required');
}

$action = $_POST['action'] ?? '';

switch ($action) {
case 'start':
case 'stop':
case 'restart':
case 'sync':
case 'prune':
  [$ok, $message] = rc($action);
  respond($ok, $message, status());

case 'destroy':
  if (($_POST['confirm'] ?? '') !== 'delete') {
    respond(false, 'Deletion not confirmed.');
  }
  [$ok, $message] = rc('destroy');
  respond($ok, $message, status());

case 'validate':
  [$ok, $message] = validate_config(str_replace("\r\n", "\n", $_POST['config'] ?? ''));
  respond($ok, $message);

case 'save':
  $config  = str_replace("\r\n", "\n", $_POST['config'] ?? '');
  $service = ($_POST['service'] ?? '') === 'enable' ? 'enable' : 'disable';
  $dataDir = rtrim(trim($_POST['data_dir'] ?? ''), '/');

  // compocd.cfg is sourced by a shell script, so only allow plain paths.
  if (!preg_match('#^/mnt/[A-Za-z0-9._/ -]+$#', $dataDir) || strpos($dataDir, '..') !== false) {
    respond(false, 'Data directory must be an absolute path under /mnt/ using letters, digits, spaces, ".", "_", "-" and "/".');
  }
  [$valid, $validation] = validate_config($config);
  if (!$valid) {
    respond(false, "Not saved, the configuration has errors:\n$validation");
  }

  if (!is_dir($plugdir) && !mkdir($plugdir, 0700, true)) {
    respond(false, "Unable to create $plugdir");
  }
  if (file_put_contents("$plugdir/config.yaml", $config) === false) {
    respond(false, 'Unable to write config.yaml');
  }
  $cfg = "SERVICE=\"$service\"\nDATA_DIR=\"$dataDir\"\n";
  if (file_put_contents("$plugdir/compocd.cfg", $cfg) === false) {
    respond(false, 'Unable to write compocd.cfg');
  }

  // Apply the new settings: restart when enabled, stop when disabled.
  [$ok, $message] = rc($service === 'enable' ? 'restart' : 'stop');
  respond($ok, "Settings saved.\n$message", status());

case 'status':
  respond(true, '', status());

case 'log':
  $log = @shell_exec('tail -n 200 /var/log/compocd.log 2>/dev/null');
  respond(true, $log ?: '');

default:
  http_response_code(400);
  respond(false, 'Unknown action');
}
