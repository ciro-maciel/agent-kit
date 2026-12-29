# ciromaciel

The free API of [ciromaciel.click](https://ciromaciel.click/developers) in Python. No key, no dependencies, Python 3.9+.

```python
from ciromaciel import Client

api = Client()
page = api.convert_page_to_markdown(url="https://example.com")
job = api.wait_for_job(api.create_speech(text="Olá!", voice="rafael"))
```

`Client(is_keyed=True)` gets a free key by itself: 300 requests a minute instead of 60. `Client(is_sandbox=True)` returns fixed examples, for tests. An error is an `ApiError` with `status`, `code` and `resolution`.
