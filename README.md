# Backup Agent

## Backup Agent container
This document provides instructions on how to build and run the `backup-agent` container using Podman.

### Prerequisites

- Ensure that you have [Podman](https://podman.io/getting-started/installation) installed on your machine.

### Building the Container

To build the `backup-agent` container, navigate to the directory containing the Dockerfile and run the following command:

```bash
    docker/podman build -t backup-agent .
    # or if there is the container registry server
    docker/podman build --build-arg CR_SERVER=$CR_SERVER -t backup-agent .
````

### Preparing config file (.env)

Copy [config.example](config.example) into .env and replace with actual values
```bash
    cp config.example .env
```

### Running the Container

To run the `backup-agent` container with host networking enabled:

```bash
    docker/podman run --rm --network host -v $(pwd)/.env:/app/.env:z --env-file /app/.env --name backup-agent localhost/backup-agent:latest
```

```text
`--rm`: Automatically removes the container after it exits, ensuring no leftover containers persist.

`--network host`: This option makes the container use the host's network stack directly, allowing it to share the same IP address and network interfaces as the host. It is useful for simplifying network communication between the container and the host or other services.

`-v $(pwd)/.env:/app/.env:z`: Binds the `.env` file from the current working directory on the host (`$(pwd)/.env`) to the `/app/.env` path inside the container. The `:z` suffix (specific to Podman) ensures proper SELinux labeling for the mounted file, making it accessible in environments with SELinux enabled.

`--env-file /app/.env`: Specifies the path to an environment file that contains environment variables to be passed into the container. Note: This path should refer to the file on the host, not inside the container.

`--name backup-agent`: Assigns the name `backup-agent` to the running container, making it easier to identify and manage.

`localhost/backup-agent:latest`: Specifies the image to use for the container. In this case, it refers to the `backup-agent` image tagged as `latest`, which was previously built and stored locally.
```

### Stopping the Container

If you need to stop the container:

```bash
docker/podman stop backup-agent
```