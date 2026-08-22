#!/bin/bash
# This is a comment
SSH_KEY="$HOME/.ssh/id_ed25519"
EMAIL="erycamel@gmail.com"

echo "git.sh script executed successfully!"

git config --global user.email "erycamel@gmail.com"
git config --global user.name "Ery Camel"

# Buat folder ~/.ssh jika belum ada
mkdir -p "$HOME/.ssh"
chmod 700 "$HOME/.ssh"

# Cek apakah SSH key sudah ada
if [ ! -f "$SSH_KEY" ]; then
    echo "SSH key tidak ditemukan."
    echo "Membuat SSH key baru..."

    ssh-keygen -t ed25519 -C "$EMAIL" -f "$SSH_KEY" -N ""

    echo "SSH key berhasil dibuat."
else
    echo "SSH key sudah ada."
fi

# Jalankan ssh-agent jika belum berjalan
if [ -z "$SSH_AUTH_SOCK" ]; then
    eval "$(ssh-agent -s)"
fi

# Tambahkan key ke ssh-agent
ssh-add "$SSH_KEY" 2>/dev/null

echo
echo "Public key Anda:"
echo "-------------------------"
cat "${SSH_KEY}.pub"
echo "-------------------------"
echo
echo "Silakan salin public key di atas ke:"
echo "https://github.com/settings/keys"