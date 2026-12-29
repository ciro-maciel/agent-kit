"""Client for https://api.ciromaciel.click. The contract: https://ciromaciel.click/openapi.json"""
import json
import time
import urllib.error
import urllib.parse
import urllib.request

__all__ = ["ApiError", "Client"]
__version__ = "1.0.0"

HOST = "https://api.ciromaciel.click"
JWT_BEARER = "urn:ietf:params:oauth:grant-type:jwt-bearer"
USER_AGENT = f"ciromaciel-python/{__version__}"


class ApiError(Exception):
    """A refused call. `resolution` says what to do next."""

    def __init__(self, status, problem):
        super().__init__(problem.get("detail") or problem.get("error_description") or f"The API answered {status}")
        self.status = status
        self.code = problem.get("code") or problem.get("error") or "unknown"
        self.resolution = problem.get("resolution")


class Client:
    def __init__(self, is_keyed=False, is_sandbox=False, host=HOST, timeout=90):
        self.host = host
        self.base = f"{host}/sandbox" if is_sandbox else host
        self.is_keyed = is_keyed
        self.timeout = timeout
        self._assertion = None
        self._token = None
        self._expires_at = 0

    def _send(self, method, url, data=None, headers=None):
        request = urllib.request.Request(url, data=data, method=method, headers={"Accept": "application/json", "User-Agent": USER_AGENT, **(headers or {})})
        try:
            with urllib.request.urlopen(request, timeout=self.timeout) as response:
                return json.load(response)
        except urllib.error.HTTPError as error:
            try:
                problem = json.load(error)
            except ValueError:
                problem = {}
            raise ApiError(error.code, problem) from None

    def _access_token(self):
        """A free key: registered once per client, exchanged again a minute before it expires."""
        if self._token and time.time() < self._expires_at:
            return self._token
        if not self._assertion:
            self._assertion = self._send("POST", f"{self.host}/agent/identity", b'{"type":"anonymous"}', {"Content-Type": "application/json"})["identity_assertion"]
        form = urllib.parse.urlencode({"grant_type": JWT_BEARER, "assertion": self._assertion}).encode()
        answer = self._send("POST", f"{self.host}/oauth2/token", form, {"Content-Type": "application/x-www-form-urlencoded"})
        self._token = answer["access_token"]
        self._expires_at = time.time() + answer["expires_in"] - 60
        return self._token

    def call(self, method, path, body=None, query=None, idempotency_key=None):
        """Any operation of the API."""
        headers = {}
        if body is not None:
            headers["Content-Type"] = "application/json"
        if idempotency_key:
            headers["Idempotency-Key"] = idempotency_key
        if self.is_keyed:
            headers["Authorization"] = f"Bearer {self._access_token()}"
        search = urllib.parse.urlencode({key: value for key, value in (query or {}).items() if value is not None})
        return self._send(method, f"{self.base}{path}{'?' + search if search else ''}", None if body is None else json.dumps(body).encode(), headers)

    def create_password(self, **body):
        return self.call("POST", "/v1/passwords", body)

    def compare_timezones(self, **body):
        return self.call("POST", "/v1/timezone-comparisons", body)

    def create_chart(self, **body):
        return self.call("POST", "/v1/charts", body)

    def create_favicon(self, **body):
        return self.call("POST", "/v1/favicons", body)

    def create_background(self, **body):
        return self.call("POST", "/v1/backgrounds", body)

    def create_mindmap(self, **body):
        return self.call("POST", "/v1/mindmaps", body)

    def convert_page_to_markdown(self, **body):
        return self.call("POST", "/v1/markdown", body)

    def create_speech(self, **body):
        """Starts a job. Follow it with wait_for_job."""
        return self.call("POST", "/v1/speeches", body)

    def run_batch(self, **body):
        return self.call("POST", "/v1/batch", body)

    def get_job(self, job_id):
        return self.call("GET", f"/v1/jobs/{urllib.parse.quote(job_id, safe='')}")

    def list_tools(self, **query):
        return self.call("GET", "/v1/tools", query=query)

    def list_books(self, **query):
        return self.call("GET", "/v1/books", query=query)

    def get_book(self, slug):
        return self.call("GET", f"/v1/books/{urllib.parse.quote(slug, safe='')}")

    def search_site(self, q, **query):
        return self.call("GET", "/v1/search", query={"q": q, **query})

    def get_usage(self):
        return self.call("GET", "/v1/usage")

    def wait_for_job(self, job, timeout=120, interval=2):
        """Reads a job until it ends. A failed job is returned with its status."""
        deadline = time.time() + timeout
        while job["status"] not in ("succeeded", "failed"):
            if time.time() > deadline:
                raise TimeoutError(f"The job {job['id']} did not end in {timeout} seconds. Read it again with get_job.")
            time.sleep(interval)
            job = self.get_job(job["id"])
        return job
