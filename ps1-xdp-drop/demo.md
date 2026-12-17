# PS1 Demo (XDP drop TCP port)

Manual 3-terminal demo using `nc` (OpenBSD netcat).

## Terminal 1 - start listeners

```sh
nc -lk 127.0.0.1 4040 &
nc -lk 127.0.0.1 8080 &
jobs -l
```

## Terminal 2 - attach XDP dropper

```sh
cd /home/sakkshm/Programming/golang/accuknox-assignment/ps1-xdp-drop
make build
sudo ./ps1 -iface lo -port 4040
```

Expected:

```text
dropping TCP dst port 4040 on lo (xdpgeneric); Ctrl+C to stop
```

## Terminal 3 - test

```sh
nc -vz -w 2 127.0.0.1 4040; echo "4040 exit:$?"   # expect BLOCKED/timeout (non-zero)
nc -vz -w 2 127.0.0.1 8080; echo "8080 exit:$?"   # expect success (0)
```

What to see:

- `4040` -> fails/times out (dropped by XDP on loopback ingress).
- `8080` -> connects successfully.

## Dynamic config demo

Terminal 2: `Ctrl+C`, then:

```sh
sudo ./ps1 -iface lo -port 8080
```

Terminal 3:

```sh
nc -vz -w 2 127.0.0.1 8080; echo "8080 exit:$?"   # now BLOCKED
nc -vz -w 2 127.0.0.1 4040; echo "4040 exit:$?"   # now PASS
```

## Cleanup

Terminal 2: `Ctrl+C`

Terminal 1:

```sh
kill %1 %2
```
