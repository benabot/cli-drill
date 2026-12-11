"""Run a Linux SSH client/server on loopback with temporary keys and storage."""

import os
from pathlib import Path
import pwd
import shlex
import socket
import subprocess

from snapshot import require


def check_ssh(binary, root):
    key, host_key = root / "client", root / "host"
    for path in (key, host_key):
        subprocess.run(["ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-f", path], check=True)
    known_hosts = root / "known_hosts"
    config = root / "sshd_config"
    account = pwd.getpwuid(os.getuid()).pw_name
    config.write_text(
        f'HostKey "{host_key}"\n'
        f'AuthorizedKeysFile "{key}.pub"\n'
        f"AllowUsers {account}\n"
        "AuthenticationMethods publickey\n"
        "PasswordAuthentication no\n"
        "KbdInteractiveAuthentication no\n"
        "UsePAM yes\n"
        "StrictModes no\n"
        "PermitRootLogin no\n"
        "PermitUserEnvironment no\n"
        "DisableForwarding yes\n"
        "PrintMotd no\n"
    )
    def remote(args, tty=False, data=b""):
        with socket.socket(socket.AF_INET) as listener:
            listener.bind(("127.0.0.1", 0))
            listener.listen(1)
            listener.settimeout(10)
            port = listener.getsockname()[1]
            known_hosts.write_text(f"[127.0.0.1]:{port} " + Path(f"{host_key}.pub").read_text())
            command = (
                ("test -t 0 && test -t 1 && " if tty else "") +
                "exec /usr/bin/env -i " +
                shlex.join([f"HOME={root}", f"XDG_DATA_HOME={root}", "PATH=", "TERM=dumb", str(binary), *args])
            )
            with subprocess.Popen(
                ["ssh", "-F", "/dev/null", "-o", "BatchMode=yes", "-o", "StrictHostKeyChecking=yes",
                 "-o", f"UserKnownHostsFile={known_hosts}", "-o", "GlobalKnownHostsFile=/dev/null",
                 "-o", "IdentitiesOnly=yes", "-o", "IdentityAgent=none", "-o", "ConnectTimeout=10",
                 "-o", "LogLevel=ERROR", "-i", key, "-p", str(port),
                 "-tt" if tty else "-T", f"{account}@127.0.0.1", command],
                stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.PIPE,
            ) as client:
                try:
                    connection, _ = listener.accept()
                    with connection, (root / "sshd.log").open("w+") as log:
                        server = subprocess.Popen(
                            ["sudo", "-n", "/usr/sbin/sshd", "-i", "-e", "-f", config],
                            stdin=connection, stdout=connection, stderr=log,
                        )
                        connection.close()
                        try:
                            output, error = client.communicate(data, timeout=20)
                            log.seek(0)
                            require(client.returncode == 0, f"SSH scenario failed: {error!r}, {log.read()}")
                            return output.decode()
                        finally:
                            if server.poll() is None:
                                server.terminate()
                            server.wait(timeout=10)
                finally:
                    if client.poll() is None:
                        client.kill()

    require("Correct answers: 1/1" in remote(["train"], data=b"pwd\n"), "text training over SSH failed")
    require("Completed exercises: 1" in remote(["stats"]), "SSH progress was not persisted")
    require("show the version and build SHA" in remote(["--help"], tty=True), "SSH PTY help failed")
    print("OK loopback SSH: redirected training and saved progress, help over a requested PTY", flush=True)
