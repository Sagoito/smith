# Implementation plan — Trusted target

[Specification](spec.md) · [Contract](contracts/target.md) · [Model](data-model.md)

## Technical context

Read operator settings in the host adapter. Validate names before matching
issue URLs and requests. Persist the target with the pinned base. Derive
API paths and links from that binding. Revalidate metadata and the active
login on resume and before public writes.

## Constitution check

The host owns authority and credentials. Agents receive task evidence only.
Keep all existing verification, review and publication gates.

## Verification

Run the [offline rehearsal](quickstart.md) with fake Git and GitHub hosts.
