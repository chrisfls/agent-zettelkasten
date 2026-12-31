# Spec Delta

## REMOVED Requirements

### Requirement: Orbs only
**Reason**: Everyone who can write in an orb's thread can read what the orb can read, so an orb gets no archive.
**Migration**: Delete `zettelkasten/` from the Amp User Plugins repository. `zettel backfill` on a computer records what happened in orbs.

### Requirement: zettel at the plugin's version
**Reason**: Orbs get no `zettel`.
**Migration**: None.

### Requirement: Archive settings in the agent's shell
**Reason**: Orbs get no archive.
**Migration**: Delete the `ZETTEL_*` variables from the Amp settings.

### Requirement: Archive ready
**Reason**: Orbs get no archive.
**Migration**: Take the archive's repository out of the Amp GitHub app's access.

### Requirement: Summarizer in orbs
**Reason**: Orbs get no archive to summarize.
**Migration**: None. `ZETTEL_SUMMARIZER` still works elsewhere.

### Requirement: Quiet and safe
**Reason**: The plugin no longer exists.
**Migration**: None.
