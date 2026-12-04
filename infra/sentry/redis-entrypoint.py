import os
import sys
from urllib.parse import quote, urlsplit


redis_url = urlsplit(os.environ["REDIS_URL"])
shared_password = os.environ.pop("SENTRY_SHARED_REDIS_PASSWORD", "")
if (
    shared_password
    and redis_url.hostname == "redis"
    and redis_url.port in (None, 6379)
    and redis_url.password is None
):
    username, _, host = redis_url.netloc.rpartition("@")
    netloc = f"{username}:{quote(shared_password, safe='')}@{host}"
    os.environ["REDIS_URL"] = redis_url._replace(netloc=netloc).geturl()

os.execvp(sys.argv[1], sys.argv[1:])
