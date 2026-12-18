# PS2 Demo (cgroup/connect4 process port filter)

## Terminal 1 - start listeners

```sh
nc -lk 127.0.0.1 4040 &
nc -lk 127.0.0.1 8080 &
jobs -l
```

## Terminal 2 - attach the filter

```sh
cd /home/sakkshm/Programming/golang/accuknox-assignment/ps2-process-filter
make build
sudo ./ps2 -comm nc -port 4040
```

Expected:

```text
allowing only TCP port 4040 for comm="nc" (cgroup=/sys/fs/cgroup); Ctrl+C to stop
```

## Terminal 1 (or Terminal 3) - test

```sh
# nc -> 4040 (allowed)
nc -vz -w 2 127.0.0.1 4040; echo "exit:$?"

# nc -> 8080 (blocked by BPF, expect EPERM / non-zero)
nc -vz -w 2 127.0.0.1 8080; echo "exit:$?"

# different process -> 8080 (should PASS, not restricted)
curl -m 2 http://127.0.0.1:8080/; echo "curl exit:$?"
```

What to see:

- `nc ... 4040` -> succeeds (`Connection ... succeeded!`, `exit:0`)
- `nc ... 8080` -> fails with `Operation not permitted` (`exit` non-zero)
- `curl ... 8080` -> succeeds (`curl exit:0`) because `curl`'s comm is not `nc`

## Cleanup

Terminal 2: `Ctrl+C`

Terminal 1:

```sh
kill %1 %2
```
