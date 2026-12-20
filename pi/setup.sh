#!/usr/bin/env bash
# Sets up a freshly flashed Raspberry Pi OS Lite (64-bit) to run celestial-melody. The README's "Setting up
# a Pi" copies this folder to the Pi beside compose.yaml and .env, then runs this with sudo. It is safe to
# run again.
set -euo pipefail

DEVICE_DIRECTORY="$(cd "$(dirname "$0")/.." && pwd)"
DEVICE_USER="${SUDO_USER:?Run this with sudo}"
BOOT_COMMAND_LINE=/boot/firmware/cmdline.txt
BOOT_CONFIG=/boot/firmware/config.txt

for required_file in compose.yaml .env; do
  if [[ ! -f "$DEVICE_DIRECTORY/$required_file" ]]; then
    echo "Copy $required_file to $DEVICE_DIRECTORY first" >&2
    exit 1
  fi
done

# .env holds the Spotify client secret
chmod 600 "$DEVICE_DIRECTORY/.env"

echo "== Installing Docker"
apt-get update
apt-get install -y docker.io docker-compose
usermod -aG docker "$DEVICE_USER"
systemctl enable docker

echo "== Keeping the Pi's sound module away from the LED panel"
# The matrix driver exits while snd_bcm2835 is loaded, and dtparam=audio=off alone doesn't stop it loading
echo "blacklist snd_bcm2835" > /etc/modprobe.d/blacklist-rgb-matrix.conf
update-initramfs -u
if lsmod | grep -q "^snd_bcm2835"; then
  modprobe -r snd_bcm2835
fi

echo "== Keeping a CPU core free for refreshing the LED panel"
if ! grep -q "isolcpus=3" "$BOOT_COMMAND_LINE"; then
  sed -i '1 s/$/ isolcpus=3/' "$BOOT_COMMAND_LINE"
fi

echo "== Keeping the Wi-Fi awake"
# With power saving on, the Pi's Wi-Fi dozes between beacons and is slow to answer a phone that opens the
# display's page. 2 is NetworkManager's value for off, and the file is named to be read after any default
printf '[connection]\nwifi.powersave = 2\n' > /etc/NetworkManager/conf.d/wifi-powersave-off.conf

echo "== Turning off Bluetooth"
# The display only ever uses the Pi's Wi-Fi. [all] is repeated in case the file ends in another section
if ! grep -q "^dtoverlay=disable-bt" "$BOOT_CONFIG"; then
  printf '\n[all]\ndtoverlay=disable-bt\n' >> "$BOOT_CONFIG"
fi
systemctl disable --now bluetooth.service

echo "== Turning off cloud-init"
# cloud-init set the Pi up from the Imager's settings on its first boot. It has nothing left to do, and
# took 7.6 seconds of every boot after that
touch /etc/cloud/cloud-init.disabled

echo "== Installing the boot dot"
# A Pi set up before v0.2.0 has the boot light that the dot replaced
if [[ -f /etc/systemd/system/celestial-melody-boot-light.service ]]; then
  systemctl disable celestial-melody-boot-light.service
  rm /etc/systemd/system/celestial-melody-boot-light.service /usr/local/bin/celestial-melody-boot-light
fi
install -m 755 "$DEVICE_DIRECTORY/pi/boot_dot.py" /usr/local/bin/celestial-melody-boot-dot
install -m 644 "$DEVICE_DIRECTORY/pi/celestial-melody-boot-dot.service" /etc/systemd/system/
systemctl enable celestial-melody-boot-dot.service

echo "== Starting celestial-melody"
cd "$DEVICE_DIRECTORY"
docker compose pull
docker compose up -d

echo "== Done. Reboot with 'sudo reboot' to finish: the boot dot and the free CPU core start with the Pi."
