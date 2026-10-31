
import os
import secrets
import subprocess
import time
import urllib.request
import urllib.error
import http.client

URL = "http://localhost/get"

# Generate a random JWT secret
env = os.environ.copy()
env["JWT_SECRET"] = secrets.token_hex(32)


def send_request(token=None):
    headers = {}

    if token:
        headers["Authorization"] = f"Bearer {token}"

    request = urllib.request.Request(URL, headers=headers)

    try:
        with urllib.request.urlopen(request, timeout=5) as response:
            return response.status, response.read().decode()

    except urllib.error.HTTPError as error:
        return error.code, error.read().decode()


def test(name, token, expected):
    print(f"\n--- {name} ---")

    try:
        status, body = send_request(token)
        passed = status == expected

        print(f"Expected: HTTP {expected}")
        print(f"Received: HTTP {status}")
        print(f"Result: {'PASS' if passed else 'FAIL'}")
        print(f"Response: {body[:300]}")

        return passed

    except (OSError, http.client.HTTPException) as error:
        print(f"Result: FAIL")
        print(f"Error: {error}")
        return False


def wait_for_proxy():
    print("\nWaiting for proxy to become ready...")

    for attempt in range(30):
        try:
            status, _ = send_request()

            if status == 401:
                print("Proxy is ready!")
                return

        except (OSError, http.client.HTTPException):
            pass

        time.sleep(1)

    raise RuntimeError("Proxy did not become ready within 30 attempts")


def main():
    print("=== Starting JWT Reverse Proxy ===")

    # Start Docker containers with the generated secret
    subprocess.run(
        ["docker", "compose", "up", "-d", "--force-recreate"],
        env=env,
        check=True
    )

    # Wait for the Go server to start
    wait_for_proxy()

    # Generate a valid JWT using our Go application
    print("\n=== Generating JWT ===")

    token = subprocess.check_output(
        [
            "docker", "compose", "run", "--rm", "-T",
            "proxy", "go", "run", ".", "-token", "alice"
        ],
        env=env,
        text=True
    ).strip()

    if not token:
        raise RuntimeError("JWT generation failed")

    print(f"JWT: {token}")

    # Run authentication tests
    print("\n=== Running Tests ===")

    results = [
        test("Test 1: Without JWT", None, 401),
        test("Test 2: With Valid JWT", token, 200),
    ]

    # Print summary
    passed = sum(results)
    failed = len(results) - passed

    print("\n========================")
    print("       SUMMARY")
    print("========================")
    print(f"Passed: {passed}/{len(results)}")
    print(f"Failed: {failed}/{len(results)}")

    if failed == 0:
        print("\nAll tests passed!")
    else:
        print("\nSome tests failed!")

    return failed == 0


if __name__ == "__main__":
    try:
        success = main()
        raise SystemExit(0 if success else 1)

    except (
        subprocess.CalledProcessError,
        RuntimeError,
        OSError,
        http.client.HTTPException
    ) as error:
        print(f"\nERROR: {error}")
        raise SystemExit(1)

