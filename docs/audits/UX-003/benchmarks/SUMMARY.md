# Локальные медианы

189 исходных замеров, 3 повтора на конфигурацию. Колонки показывают медианы, ms/op, байты кадра, B/op и allocs/op.

| Сценарий | Версия | Тема | Символы | ms/op | frame-B | B/op | allocs/op |
|---|---|---|---|---:|---:|---:|---:|
| combat/120x40 | baseline | Classic | U | 2.047 | 35181 | 967500 | 4047 |
| combat/120x40 | current | Classic | ASCII | 1.673 | 32819 | 1032942 | 3453 |
| combat/120x40 | current | Classic | U | 1.816 | 35181 | 956401 | 3451 |
| combat/120x40 | current | Dark | ASCII | 2.045 | 35204 | 1108482 | 8132 |
| combat/120x40 | current | Dark | U | 2.514 | 37566 | 1075699 | 8130 |
| combat/120x40 | ux002 | Classic | U | 2.050 | 35181 | 966609 | 3976 |
| combat/120x40 | ux002 | Dark | U | 2.458 | 37566 | 1085855 | 8656 |
| combat/160x50 | baseline | Classic | U | 3.459 | 67433 | 1824379 | 4796 |
| combat/160x50 | current | Classic | ASCII | 2.813 | 63922 | 1934090 | 4213 |
| combat/160x50 | current | Classic | U | 3.034 | 67433 | 1817186 | 4210 |
| combat/160x50 | current | Dark | ASCII | 3.273 | 66824 | 2027593 | 9620 |
| combat/160x50 | current | Dark | U | 3.852 | 70335 | 1902480 | 9617 |
| combat/160x50 | ux002 | Classic | U | 3.352 | 67433 | 1819476 | 4505 |
| combat/160x50 | ux002 | Dark | U | 4.431 | 70335 | 1905264 | 9913 |
| combat/80x24 | baseline | Classic | U | 0.972 | 8015 | 224814 | 3014 |
| combat/80x24 | current | Classic | ASCII | 0.761 | 6657 | 233796 | 2582 |
| combat/80x24 | current | Classic | U | 0.772 | 8015 | 219916 | 2578 |
| combat/80x24 | current | Dark | ASCII | 1.046 | 7939 | 302224 | 5883 |
| combat/80x24 | current | Dark | U | 1.172 | 9297 | 290521 | 5881 |
| combat/80x24 | ux002 | Classic | U | 0.971 | 8015 | 226710 | 3097 |
| combat/80x24 | ux002 | Dark | U | 1.305 | 9297 | 297826 | 6401 |
| dungeon/120x40 | baseline | Classic | U | 1.997 | 34981 | 959930 | 3910 |
| dungeon/120x40 | current | Classic | ASCII | 1.663 | 32653 | 1017196 | 3316 |
| dungeon/120x40 | current | Classic | U | 1.773 | 34981 | 948846 | 3313 |
| dungeon/120x40 | current | Dark | ASCII | 2.292 | 34972 | 1098154 | 7805 |
| dungeon/120x40 | current | Dark | U | 2.199 | 37300 | 1065386 | 7803 |
| dungeon/120x40 | ux002 | Classic | U | 2.020 | 34981 | 959041 | 3839 |
| dungeon/120x40 | ux002 | Dark | U | 2.400 | 37300 | 1075524 | 8329 |
| dungeon/160x50 | baseline | Classic | U | 3.277 | 67233 | 1816357 | 4660 |
| dungeon/160x50 | current | Classic | ASCII | 2.768 | 63756 | 1926068 | 4077 |
| dungeon/160x50 | current | Classic | U | 3.063 | 67233 | 1809160 | 4074 |
| dungeon/160x50 | current | Dark | ASCII | 3.242 | 66592 | 2016499 | 9294 |
| dungeon/160x50 | current | Dark | U | 3.933 | 70069 | 1891398 | 9291 |
| dungeon/160x50 | ux002 | Classic | U | 3.240 | 67233 | 1811451 | 4369 |
| dungeon/160x50 | ux002 | Dark | U | 3.730 | 70069 | 1894172 | 9587 |
| dungeon/80x24 | baseline | Classic | U | 0.968 | 7907 | 222190 | 2910 |
| dungeon/80x24 | current | Classic | ASCII | 0.756 | 6577 | 231092 | 2490 |
| dungeon/80x24 | current | Classic | U | 0.755 | 7907 | 217212 | 2486 |
| dungeon/80x24 | current | Dark | ASCII | 1.045 | 7817 | 296184 | 5657 |
| dungeon/80x24 | current | Dark | U | 1.054 | 9147 | 284481 | 5655 |
| dungeon/80x24 | ux002 | Classic | U | 0.968 | 7907 | 224087 | 2993 |
| dungeon/80x24 | ux002 | Dark | U | 1.262 | 9147 | 291868 | 6163 |
| town/120x40 | baseline | Classic | U | 2.704 | 18041 | 590839 | 8880 |
| town/120x40 | current | Classic | ASCII | 2.103 | 14944 | 554257 | 8291 |
| town/120x40 | current | Classic | U | 2.438 | 18043 | 580700 | 8356 |
| town/120x40 | current | Dark | ASCII | 2.553 | 17284 | 653900 | 13256 |
| town/120x40 | current | Dark | U | 2.860 | 20383 | 660502 | 13321 |
| town/120x40 | ux002 | Classic | U | 2.654 | 18041 | 590887 | 8883 |
| town/120x40 | ux002 | Dark | U | 3.304 | 20381 | 670620 | 13847 |
| town/160x50 | baseline | Classic | U | 4.153 | 28985 | 1003401 | 13431 |
| town/160x50 | current | Classic | ASCII | 3.343 | 24374 | 975357 | 13023 |
| town/160x50 | current | Classic | U | 4.005 | 28985 | 1001142 | 13138 |
| town/160x50 | current | Dark | ASCII | 4.050 | 27152 | 1143673 | 19034 |
| town/160x50 | current | Dark | U | 4.523 | 31763 | 1089459 | 19145 |
| town/160x50 | ux002 | Classic | U | 4.203 | 28985 | 1003448 | 13434 |
| town/160x50 | ux002 | Dark | U | 4.705 | 31763 | 1092255 | 19442 |
| town/80x24 | baseline | Classic | U | 1.197 | 5929 | 183395 | 3690 |
| town/80x24 | current | Classic | ASCII | 0.794 | 4424 | 180083 | 3050 |
| town/80x24 | current | Classic | U | 0.875 | 5929 | 175419 | 3069 |
| town/80x24 | current | Dark | ASCII | 1.033 | 5661 | 248784 | 6165 |
| town/80x24 | current | Dark | U | 1.243 | 7166 | 245656 | 6183 |
| town/80x24 | ux002 | Classic | U | 1.128 | 5929 | 183442 | 3693 |
| town/80x24 | ux002 | Dark | U | 1.462 | 7166 | 254191 | 6808 |

| Сравнение | Тема | Время | frame-B | B/op | allocs/op |
|---|---|---:|---:|---:|---:|
| Unicode UX-003 / UX-002 | Classic | -22.5% … -4.7% | +0.0% … +0.0% | -4.4% … -0.1% | -16.9% … -2.2% |
| Unicode UX-003 / UX-002 | Dark | -16.5% … +5.5% | +0.0% … +0.0% | -3.4% … -0.1% | -9.2% … -1.5% |
| ASCII / Unicode UX-003 | Classic | -16.5% … +0.2% | -25.4% … -5.2% | -4.6% … +8.0% | -0.9% … +0.2% |
| ASCII / Unicode UX-003 | Dark | -18.7% … +4.2% | -21.0% … -5.0% | -1.0% … +6.6% | -0.6% … +0.0% |

## Чередование версий Dark Fantasy

| Сценарий | UX-002, мс | UX-003, мс | Δ времени |
|---|---:|---:|---:|
| combat/120x40 | 2.528 | 2.283 | -9.7% |
| combat/160x50 | 3.869 | 3.596 | -7.1% |
| dungeon/120x40 | 2.599 | 2.194 | -15.6% |
| dungeon/160x50 | 3.855 | 3.573 | -7.3% |
