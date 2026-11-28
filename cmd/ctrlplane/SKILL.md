---
name: ctrlplane
description: Manage hosted Kubernetes control planes on ctrlplane.run with the ctrlplane CLI. Use it to create, list or delete control planes, connect kubectl to one, apply CRDs, deploy controllers (operators), read their logs, and turn plugins on or off. Use when the user mentions ctrlplane, ctrlplane.run, or a hosted control plane for their operator.
---

# ctrlplane CLI

`ctrlplane` controls hosted Kubernetes control planes on ctrlplane.run.
A control plane is a Kubernetes API server without nodes.
Users put their CRDs and their controllers (operators) on it.

## Rules

- Do not run `ctrlplane login`. It opens a browser. Tell the user to run it.
- Get approval from the user before `delete`, `rm` or `plugin off`.
- `delete` asks for confirmation on stdin. After the user approves, add `--yes`.
- Do not use `logs -f`. It does not stop. Use `logs <controller> --tail 100`.
- `plugin on` and `plugin off` restart the API server for some seconds. Tell the user before you do this.
- Tables and kubectl output go to stdout. Messages go to stderr.

## Names

- The full name of a control plane starts with the user name: `create dev` makes `alice-dev`.
- All commands accept the two names: `dev` or `alice-dev`.

## Select a control plane

Most commands use the current control plane. Set it with `use`:

```sh
ctrlplane use dev
```

- `use` adds the context `ctrlplane-<name>` to the kubeconfig and switches to it. Then plain `kubectl` works.
- To use a different control plane for one command, add `--cp <name>`.

## Control planes

```sh
ctrlplane list                     # name, status, endpoint
ctrlplane create dev --wait        # waits until the status is Ready
ctrlplane delete dev --yes         # only after the user approves
ctrlplane kubeconfig dev           # prints a kubeconfig that signs in through kubelogin
```

## Kubernetes resources

These commands run kubectl on the current control plane. kubectl must be on the PATH.

```sh
ctrlplane apply -f crds/           # a file, a directory, or - for stdin
ctrlplane get apis                 # the CRDs
ctrlplane get virtualmachines -A
ctrlplane kubectl -- auth whoami   # any other kubectl command
```

## Controllers

```sh
ctrlplane controllers              # ready, status, restarts, age, last exit
ctrlplane deploy guestbook --image ghcr.io/you/guestbook:v1 --env LOG_LEVEL=debug -- --leader-elect
ctrlplane deploy -f config/manager/manager.yaml
ctrlplane logs guestbook --tail 100
ctrlplane logs guestbook --previous   # the run before the last restart
ctrlplane restart guestbook
ctrlplane rm guestbook             # only after the user approves; the CRs stay
```

- To update a controller, deploy it again with the same name.
- With `-f`, the CLI reads the image, args, env, limits, probes and webhook port from the Deployment. Flags override the file.
- The args after `--` go to the controller.
- For a private image, send the token on stdin: `echo "$TOKEN" | ctrlplane deploy <name> --image <image> --registry-user <user> --registry-password-stdin`.
- For all flags, run `ctrlplane deploy --help`.

## Plugins

Plugins are operators that the platform runs, for example a Crossplane provider.

```sh
ctrlplane plugins                       # all plugins, and which are on
ctrlplane plugin on crossplane-aws-s3
ctrlplane plugin off crossplane-aws-s3  # fails while its resources exist
```

## Find why a controller fails

1. Run `ctrlplane controllers`. Look at READY, RESTARTS and LAST EXIT.
2. Run `ctrlplane logs <controller> --tail 200`.
3. If it restarts, run `ctrlplane logs <controller> --previous`.
4. Fix the cause. Then deploy again, or run `ctrlplane restart <controller>`.

## Errors

- "not signed in" or "session expired": tell the user to run `ctrlplane login`.
- "no control plane selected": run `ctrlplane list`, then `ctrlplane use <name>`.
- "you have no control plane": run `ctrlplane list` to see the names.
- The platform refuses: the CLI shows the reason. Tell the reason to the user.
