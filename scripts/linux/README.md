# Timings on Linux

Times a series of commits of Regolar on a fresh Linux machine, which then switches itself off. Nothing here starts a machine. No results yet: the timings so far are all from a Mac.

1. `scripts/linux/pack.sh REGOLAR_DIR FRESH_TOML OUT.tgz STAGE=COMMIT ...` makes one file with this repository, the engine at each commit, and the unseen patterns. For the four changes in Regolar:

   ```
   scripts/linux/pack.sh ../regolar docs/reports/data/rebar-fresh-arm64-2027-01-01/fresh.toml timing.tgz \
     1=f6a193d 2=1a61b5e 3=29c75c2 4=fa4149f
   ```
2. A machine with Ubuntu 24.04 unpacks it as root, with `--no-same-owner` because git refuses folders of others, and runs `bash run.sh`. It installs compilers, Go 1.27.5 and Rust, and downloads gitleaks, Coraza, GoAWK and rebar at fixed commits.
3. It times Go twice and each stage: the 238 benchmarks with gitleaks and Coraza in 10 rounds, then the unseen patterns twice, next to Rust and RE2.
4. It packs the raw data into `results.tgz`, sends it to the address in `PUT` if there is one, and switches the machine off. If anything hangs, it switches off after `HOURS`, 4 if not given.

With `WAIT=30` it stays on for 30 minutes at the end, so that `results.tgz` can be copied from it. Start the machine so that switching off stops it and does not delete it. Then the results can still be read if sending failed.

**How long:** about 1 hour 45 minutes, by estimate: 15 minutes for the set-up, 60 for the 10 rounds, 30 for the unseen patterns. On an M1 Max a round of six engines takes 4 minutes.

**Which machines:** 8 processors and 32 GB, one each of `m7i.2xlarge` (Intel), `m7a.2xlarge` (AMD) and `m8g.2xlarge` (Graviton), or `m7g.2xlarge` where that is not offered, with a disk of 40 GB. Smaller ones have too few processors for the tests with many goroutines.

`SMOKE=1 bash run.sh` tries every part without the set-up, in 4 minutes, and leaves the machine on. That works on a Mac too, and is how the script was tested. The set-up has not run yet.
