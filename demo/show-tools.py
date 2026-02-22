import sys, json
d = json.load(sys.stdin)
for t in sorted(d["result"]["tools"], key=lambda x: x["name"]):
    print(f'  {t["name"]:35s} {t["description"]}')
