import json
from datetime import datetime, timezone

INC = 2

# current time and date
# datetime object
time = datetime.now(timezone.utc)

major = time.strftime("%y")  # str(time.year)[:-2]
minor = time.month
patch = time.day

config = json.load(open("version.json"))

# print(config)

build = config.get("build", 0)
# major, minor, patch = [int(x) for x in config["version"].split(".")]

build += INC

# if build % 10 == 0:
#     patch += INC

# if patch % 10 == 0:
#     minor += INC
#     patch = 0

# if minor > 9:
#     major += INC
#     minor = 0

config["version"] = f"{major}.{minor}.{patch}.{build}"
config["build"] = build
utctime = time.isoformat()

config["updated"] = str(utctime)

with open("version.json", "w") as f:
    json.dump(config, f, indent=4)