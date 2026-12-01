# Локальные медианы

189 исходных замеров, 3 повтора на конфигурацию. Колонки показывают медианы, ms/op, байты кадра, B/op и allocs/op.

| Сценарий | Версия | Тема | Символы | ms/op | frame-B | B/op | allocs/op |
|---|---|---|---|---:|---:|---:|---:|
| combat/120x40 | baseline | Classic | U | 2.297 | 35181 | 967500 | 4047 |
| combat/120x40 | current | Classic | ASCII | 1.881 | 32819 | 1032936 | 3453 |
| combat/120x40 | current | Classic | U | 2.870 | 35181 | 956393 | 3450 |
| combat/120x40 | current | Dark | ASCII | 2.296 | 35204 | 1108466 | 8132 |
| combat/120x40 | current | Dark | U | 2.469 | 37566 | 1075698 | 8130 |
| combat/120x40 | ux002 | Classic | U | 2.301 | 35181 | 966609 | 3976 |
| combat/120x40 | ux002 | Dark | U | 2.943 | 37566 | 1085854 | 8656 |
| combat/160x50 | baseline | Classic | U | 3.663 | 67433 | 1824375 | 4796 |
| combat/160x50 | current | Classic | ASCII | 3.086 | 63922 | 1934088 | 4213 |
| combat/160x50 | current | Classic | U | 7.598 | 67433 | 1817188 | 4210 |
| combat/160x50 | current | Dark | ASCII | 4.877 | 66824 | 2027578 | 9620 |
| combat/160x50 | current | Dark | U | 3.742 | 70335 | 1902479 | 9617 |
| combat/160x50 | ux002 | Classic | U | 3.623 | 67433 | 1819468 | 4505 |
| combat/160x50 | ux002 | Dark | U | 4.399 | 70335 | 1905259 | 9913 |
| combat/80x24 | baseline | Classic | U | 1.133 | 8015 | 224814 | 3014 |
| combat/80x24 | current | Classic | ASCII | 0.849 | 6657 | 233795 | 2582 |
| combat/80x24 | current | Classic | U | 1.230 | 8015 | 219914 | 2578 |
| combat/80x24 | current | Dark | ASCII | 1.193 | 7939 | 302225 | 5883 |
| combat/80x24 | current | Dark | U | 1.142 | 9297 | 290521 | 5881 |
| combat/80x24 | ux002 | Classic | U | 1.088 | 8015 | 226710 | 3097 |
| combat/80x24 | ux002 | Dark | U | 1.379 | 9297 | 297827 | 6401 |
| dungeon/120x40 | baseline | Classic | U | 2.448 | 34981 | 959933 | 3910 |
| dungeon/120x40 | current | Classic | ASCII | 1.728 | 32653 | 1017195 | 3316 |
| dungeon/120x40 | current | Classic | U | 2.792 | 34981 | 948841 | 3313 |
| dungeon/120x40 | current | Dark | ASCII | 2.582 | 34972 | 1098150 | 7805 |
| dungeon/120x40 | current | Dark | U | 2.698 | 37300 | 1065382 | 7803 |
| dungeon/120x40 | ux002 | Classic | U | 2.051 | 34981 | 959042 | 3839 |
| dungeon/120x40 | ux002 | Dark | U | 2.783 | 37300 | 1075524 | 8329 |
| dungeon/160x50 | baseline | Classic | U | 3.802 | 67233 | 1816352 | 4660 |
| dungeon/160x50 | current | Classic | ASCII | 3.162 | 63756 | 1926063 | 4077 |
| dungeon/160x50 | current | Classic | U | 4.387 | 67233 | 1809157 | 4074 |
| dungeon/160x50 | current | Dark | ASCII | 3.550 | 66592 | 2016492 | 9294 |
| dungeon/160x50 | current | Dark | U | 3.905 | 70069 | 1891383 | 9291 |
| dungeon/160x50 | ux002 | Classic | U | 3.508 | 67233 | 1811443 | 4369 |
| dungeon/160x50 | ux002 | Dark | U | 4.197 | 70069 | 1894166 | 9587 |
| dungeon/80x24 | baseline | Classic | U | 1.090 | 7907 | 222189 | 2910 |
| dungeon/80x24 | current | Classic | ASCII | 0.879 | 6577 | 231092 | 2490 |
| dungeon/80x24 | current | Classic | U | 1.104 | 7907 | 217212 | 2486 |
| dungeon/80x24 | current | Dark | ASCII | 1.196 | 7817 | 296184 | 5657 |
| dungeon/80x24 | current | Dark | U | 1.211 | 9147 | 284479 | 5655 |
| dungeon/80x24 | ux002 | Classic | U | 1.453 | 7907 | 224084 | 2993 |
| dungeon/80x24 | ux002 | Dark | U | 1.557 | 9147 | 291866 | 6163 |
| town/120x40 | baseline | Classic | U | 2.930 | 18041 | 590835 | 8880 |
| town/120x40 | current | Classic | ASCII | 2.237 | 14944 | 554257 | 8291 |
| town/120x40 | current | Classic | U | 3.004 | 18043 | 580701 | 8356 |
| town/120x40 | current | Dark | ASCII | 2.690 | 17284 | 653893 | 13256 |
| town/120x40 | current | Dark | U | 3.185 | 20383 | 660502 | 13321 |
| town/120x40 | ux002 | Classic | U | 2.839 | 18041 | 590887 | 8883 |
| town/120x40 | ux002 | Dark | U | 3.408 | 20381 | 670622 | 13848 |
| town/160x50 | baseline | Classic | U | 4.684 | 28985 | 1003400 | 13431 |
| town/160x50 | current | Classic | ASCII | 3.612 | 24374 | 975357 | 13023 |
| town/160x50 | current | Classic | U | 5.028 | 28985 | 1001143 | 13138 |
| town/160x50 | current | Dark | ASCII | 4.486 | 27152 | 1143669 | 19034 |
| town/160x50 | current | Dark | U | 5.134 | 31763 | 1089455 | 19145 |
| town/160x50 | ux002 | Classic | U | 4.580 | 28985 | 1003448 | 13434 |
| town/160x50 | ux002 | Dark | U | 4.916 | 31763 | 1092251 | 19442 |
| town/80x24 | baseline | Classic | U | 1.315 | 5929 | 183394 | 3690 |
| town/80x24 | current | Classic | ASCII | 0.897 | 4424 | 180083 | 3050 |
| town/80x24 | current | Classic | U | 2.236 | 5929 | 175417 | 3069 |
| town/80x24 | current | Dark | ASCII | 1.169 | 5661 | 248780 | 6165 |
| town/80x24 | current | Dark | U | 1.439 | 7166 | 245658 | 6183 |
| town/80x24 | ux002 | Classic | U | 1.380 | 5929 | 183442 | 3693 |
| town/80x24 | ux002 | Dark | U | 1.440 | 7166 | 254192 | 6808 |

| Сравнение | Тема | Время | frame-B | B/op | allocs/op |
|---|---|---:|---:|---:|---:|
| Unicode UX-003 / UX-002 | Classic | -24.0% … +109.7% | +0.0% … +0.0% | -4.4% … -0.1% | -16.9% … -2.2% |
| Unicode UX-003 / UX-002 | Dark | -22.2% … +4.4% | +0.0% … +0.0% | -3.4% … -0.1% | -9.2% … -1.5% |
| ASCII / Unicode UX-003 | Classic | -59.9% … -20.4% | -25.4% … -5.2% | -4.6% … +8.0% | -0.9% … +0.2% |
| ASCII / Unicode UX-003 | Dark | -18.7% … +30.3% | -21.0% … -5.0% | -1.0% … +6.6% | -0.6% … +0.0% |
