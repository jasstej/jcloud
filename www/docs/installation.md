# Installation

File Browser is a single binary and can be used as standalone executable. However, it is also available as a [Docker](https://www.docker.com) image. The installation and first time setup is quite straightforward independently of which system you use.

## Binary

The quickest and easiest way to install JCloud is to download the binary manually from the [releases page](https://github.com/jasstej/jcloud/releases).

=== "Brew"

    ```sh
    brew tap jasstej/tap
    brew install jcloud
    jcloud -r /path/to/your/files
    ```

=== "Unix"

    ```sh
    # Download the latest binary from the releases page and run:
    jcloud -r /path/to/your/files
    ```

=== "Windows"

    ```sh
    # Download the latest binary from the releases page and run:
    jcloud -r /path/to/your/files
    ```

JCloud is now up and running. Read some [first boot](#first-boot) for more information.

## Docker

JCloud is available as two different Docker images, which can be found on [Docker Hub](https://hub.docker.com/r/jasstej/jcloud): a [bare Alpine image](#bare-alpine-image) and an [S6 Overlay image](#s6-overlay-image).

### Bare Alpine Image

```sh
docker run \
    -v jcloud_data:/srv \
    -v jcloud_database:/database \
    -v jcloud_config:/config \
    -p 8080:80 \
    jasstej/jcloud
```

Where `jcloud_data`, `jcloud_database` and `jcloud_config` are Docker [volumes](https://docs.docker.com/engine/storage/volumes/), where the data, database and configuration will be stored, respectively. The default configuration and database will be automatically initialized.

The default user that runs JCloud inside the container has PID 1000 and GID 1000. If, for one reason or another, you want to run the Docker container with a different user, please consult Docker's [user documentation](https://docs.docker.com/engine/containers/run/#user).

> [!NOTE]
>
> When using [bind mounts](https://docs.docker.com/engine/storage/bind-mounts/), that is, when you mount a path on the host in the container, you must manually ensure that they have the correct **permissions**. Docker does not do this automatically for you. The host directories must be readable and writable by the user running inside the container. You can use the [`chown`](https://linux.die.net/man/1/chown) command to change the owner of those paths.

JCloud is now up and running. Read the ["First Boot"](#first-boot) section for more information.

### S6 Overlay Image

The `s6` image is based on LinuxServer and leverages the [s6-overlay](https://github.com/just-containers/s6-overlay) system for a standard, highly customizable image. It should be used as follows:

```shell
docker run \
    -v /path/to/srv:/srv \
    -v /path/to/database:/database \
    -v /path/to/config:/config \
    -e PUID=$(id -u) \
    -e PGID=$(id -g) \
    -p 8080:80 \
    jasstej/jcloud:s6
```

Where:

- `/path/to/srv` contains the files root directory for JCloud
- `/path/to/config` contains a `settings.json` file
- `/path/to/database` contains a `jcloud.db` file

Both `settings.json` and `jcloud.db` will automatically be initialized if they don't exist.

JCloud is now up and running. Read the ["First Boot"](#first-boot) section for more information.

## First Boot

Your instance is now up and running. JCloud will automatically bootstrap a database, in which the configuration and the users are stored. You can find the address in which your instance is running, as well as the randomly generated password for the user `admin`, in the console logs.

> [!WARNING]
>
> The automatically generated password for the user `admin` is only displayed once. If you fail to remember it, you will need to manually delete the database and start JCloud again.

Although this is the fastest way to bootstrap an instance, we recommend you to take a look at other possible options, by checking [`config init`](cli/jcloud-config-init.md) and [`config set`](cli/jcloud-config-set.md), to make the installation as safe and customized as it can be.

If your goal is to have a public-facing deployment, we recommend taking a look at the [deployment](deployment.md) page for more information on how you can secure your installation.
