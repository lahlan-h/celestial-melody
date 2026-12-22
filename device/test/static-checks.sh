#!/usr/bin/env bash
# The checks of device/ that need no running system: syntax, shellcheck, and systemd's own verifier on
# every unit. run.sh runs this inside the test image with device/ mounted at /device.
set -euo pipefail
cd /device

bash_scripts=(provision.sh install-release.sh refuse-v0.2.3-card.sh acceptance/*.sh test/*.sh test/stubs/selector test/stubs/panel test/stubs/updater test/stubs/ssh)
sh_scripts=(helpers/*)

echo "== bash -n and sh -n"
for script in "${bash_scripts[@]}"; do
  bash -n "$script"
done
for script in "${sh_scripts[@]}"; do
  sh -n "$script"
done
echo "   ${#bash_scripts[@]} bash scripts and ${#sh_scripts[@]} sh scripts parse"

echo "== shellcheck $(shellcheck --version | sed -n 's/^version: //p')"
shellcheck --external-sources --source-path=/ "${bash_scripts[@]}" "${sh_scripts[@]}"
echo "   no findings"

echo "== systemd-analyze verify ($(systemctl --version | head -n 1))"
# What the units name must exist for the verifier: the user, the frozen programs, the release behind the
# symlink, and the mount unit that /etc/fstab would produce on the device.
useradd --system --user-group --no-create-home celestial
install -d /usr/local/lib/celestial/factory /run/celestial
install -m 0755 helpers/* test/stubs/selector /usr/local/lib/celestial/
install -m 0755 test/stubs/app test/stubs/panel test/stubs/updater /usr/local/lib/celestial/factory/
ln -s /usr/local/lib/celestial/factory /run/celestial/current
install -m 0644 units/* /etc/systemd/system/
printf '[Mount]\nWhat=/var/lib/celestial/data.img\nWhere=/data\nType=ext4\nOptions=loop\n' > /etc/systemd/system/data.mount

# The template is verified as the instance OnFailure= would start
systemd-analyze verify --man=no \
  celestial-data-check.service celestial-select.service celestial-panel.service celestial-app.service \
  celestial-updater.service celestial-deadline.timer celestial-deadline.service \
  celestial-erase-data.service celestial-fallback@celestial-app.service.service
echo "   systemd-analyze verify exited $?"
