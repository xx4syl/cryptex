# string {en/de}cryptor

## using aes-gcm & pbkdf2-sha256

## commands

- version
- create
- set
- generate
- get
- keys
- delete
- change \[password|iterations\]

## flags

| name  | default  |              hint              |        json        |
| :---: | :------: | :----------------------------: | :----------------: |
|  -f   | .cryptex |          cryptex file          |        file        |
|  -k   |          |              key               |        key         |
|  -s   |          |             string             |       string       |
|  -p   |          |            password            |      password      |
|  -i   | 600_000  |           iterations           |     iterations     |
|  -l   |    8     |       generation length        |  generationLength  |
|  -m   |   ludo   |  generation charset modifier   | generationModifier |
| -json |          | use json file instead of flags |                    |

## examples

```shell
cryptex create -f my_cryptex -i 2100000
cryptex generate -f my_cryptex -k name.secret -p superPassword123 -l 12 -m ldo
cryptex get -f my_cryptex -k name.secret -p file://password.txt >> secret.txt
cryptex keys -f my_cryptex
cryptex change iterations -f my_cryptex -i 4200000
```
