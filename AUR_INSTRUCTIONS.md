# Popugai Agent AUR Deployment Instructions

This repository is configured to automatically deploy releases to the Arch User Repository (AUR) via GitHub Actions whenever a new release is published.

## Prerequisites

To enable this functionality, you must configure the following secrets in your GitHub repository (`Settings > Secrets and variables > Actions > New repository secret`):

1.  **`AUR_USERNAME`**: Your AUR account username.
2.  **`AUR_EMAIL`**: The email address associated with your AUR account.
3.  **`AUR_SSH_PRIVATE_KEY`**: An SSH private key authorized to push to your AUR package repository.

## Setup Instructions

1.  **Create an SSH Key Pair**:
    If you don't already have a dedicated key for the AUR, generate one:
    ```bash
    ssh-keygen -t ed25519 -f ~/.ssh/aur_key -C "aur_github_actions"
    ```
2.  **Add Public Key to AUR**:
    Copy the contents of `~/.ssh/aur_key.pub` and add it to your profile on the [AUR website](https://aur.archlinux.org/).
3.  **Create GitHub Secret**:
    Copy the contents of `~/.ssh/aur_key` (the *private* key) and create a GitHub Secret named `AUR_SSH_PRIVATE_KEY`.
4.  **Create the AUR Package**:
    Before the CI can push updates, the package `popugai-agent` must be created on the AUR by pushing an initial commit manually or through the AUR web interface (if supported). Ensure you are listed as a maintainer.

## How it works

When a new GitHub Release is created (triggered by a tag starting with `v`, e.g., `v1.0.0`), the `.github/workflows/aur.yml` workflow will:

1.  Extract the version number from the tag.
2.  Update `pkgver` and `pkgrel` in `build/aur/PKGBUILD`.
3.  Calculate the SHA256 checksum of the source tarball and update `sha256sums` in `PKGBUILD`.
4.  Commit and push these changes to the AUR using your SSH credentials.
