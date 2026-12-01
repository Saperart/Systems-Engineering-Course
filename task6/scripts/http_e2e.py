#!/usr/bin/env python3
"""HTTP acceptance scenario. Run only via scripts/e2e.sh on a disposable database."""

from concurrent.futures import ThreadPoolExecutor
from datetime import date, timedelta
from http.cookiejar import CookieJar
from urllib.error import HTTPError
from urllib.parse import urlencode
from urllib.request import build_opener, HTTPCookieProcessor, Request
import json, os, secrets


def client():
    return build_opener(HTTPCookieProcessor(CookieJar()))


def request(c, path, payload=None, status=200, key=None):
    body = None if payload is None else json.dumps(payload).encode()
    req = Request(
        os.environ["APP_URL"] + "/api/" + path,
        data=body,
        headers={"Content-Type": "application/json", **({"Idempotency-Key": key} if key else {})},
    )
    try:
        resp = c.open(req, timeout=15)
    except HTTPError as err:
        resp = err
    with resp:
        result = json.load(resp)
        assert resp.status == status, (path.split("?")[0], resp.status, status)
        return result


def main():
    assert os.environ.get("DISPOSABLE_KEYS_LAB") == "yes", "use scripts/e2e.sh"
    rep, anon = client(), client()
    request(
        rep,
        "login",
        {"role": "rep", "email": os.environ["REP_EMAIL"], "password": os.environ["REP_PASSWORD"]},
    )
    request(anon, "history", status=401)
    city = "HTTP-" + secrets.token_hex(4)
    a = date.today() + timedelta(days=40)
    day = lambda n: str(a + timedelta(days=n))
    edit = lambda **fields: request(rep, "inventory", fields)
    edit(
        kind="hotel",
        name="Проверочная гостиница",
        city=city,
        address="Центр",
        zone="Europe/Moscow",
        published=True,
        amenities=["Wi-Fi"],
    )
    edit(kind="category", category=1, name="Стандарт", capacity=2)
    for number in ["204", "205"]:
        edit(kind="room", category=1, room=number)
    edit(kind="rate", category=1, night=day(1), amount=480000)
    edit(kind="rate", category=1, night=day(2), amount=520000)

    def search(**kwargs):
        params = dict(city=city, arrival=day(0), departure=day(2), party=2, amenity="Wi-Fi")
        params.update(kwargs)
        return request(anon, "search?" + urlencode(params))

    assert not search() and not search(flex=1, budget=0) and not search(flex=1, budget=999999)
    offers = search(flex=1, budget=1000000)
    assert len(offers) == 1
    offer = offers[0]
    assert (offer["arrival"], offer["departure"], offer["amount"]) == (day(1), day(3), 1000000)
    guests = [client() for _ in range(3)]
    for guest in guests:
        request(
            guest,
            "register",
            {
                "email": secrets.token_hex(8) + "@example.test",
                "name": "Гость",
                "password": secrets.token_urlsafe(18),
            },
        )
    request(guests[0], "inventory", status=403)
    item = {k: offer[k] for k in ("hotel", "category", "arrival", "departure", "amount")}
    item["party"] = 2
    edit(kind="rate", category=1, night=day(2), amount=560000)
    conflict = request(guests[0], "book", item, 409)
    assert conflict["new_amount"] == 1040000 and "code" not in conflict
    assert request(guests[0], "history") == []
    item["amount"] = conflict["new_amount"]
    # Two independent HTTP requests representing the same guest confirmation. The
    # same key on a DIFFERENT guest must not reveal or consume the first receipt.
    key = secrets.token_hex(16)
    with ThreadPoolExecutor(2) as pool:
        attempts = list(pool.map(lambda _: request(guests[0], "book", item, key=key), range(2)))
    assert attempts[0] == attempts[1], "transport replay created a second booking"
    request(guests[0], "book", dict(item, party=1), 422, key=key)
    tickets = [attempts[0], request(guests[1], "book", item, key=key)]
    assert request(guests[0], "book", item, key=key) == attempts[0], (
        "replay must return the receipt even when sold out"
    )
    codes = [t["code"] for t in tickets]
    assert len(set(codes)) == 2
    blocked = request(guests[2], "book", item, 409)
    assert "code" not in blocked
    rows = request(rep, "calendar")
    assert {x["room"] for x in rows if x["code"] in codes} == {"204", "205"}
    reduction = dict(kind="category", category=1, name="Временно одноместный", capacity=1)
    request(rep, "inventory", reduction, 409)
    categories = request(rep, "inventory")[0]["categories"]
    assert [(c["name"], c["capacity"]) for c in categories] == [("Стандарт", 2)]
    for guest, code in zip(guests, codes):
        assert [x["code"] for x in request(guest, "history")] == [code]
    request(guests[1], "cancel", {"code": codes[0]}, 403)
    request(guests[0], "cancel", {"code": codes[0]})
    request(guests[0], "cancel", {"code": codes[0]}, 403)
    assert request(guests[0], "history")[0]["status"] == "cancelled"
    assert request(guests[0], "book", item, key=key) == attempts[0]
    assert request(guests[0], "history")[0]["status"] == "cancelled", (
        "replay must not reopen a cancelled reservation"
    )
    assert request(guests[1], "history")[0]["status"] == "confirmed"
    assert search(flex=1)[0]["amount"] == 1040000
    request(guests[0], "logout", {})
    request(guests[0], "history", status=401)
    print(
        "HTTP PASS: concurrent request replay gives one receipt; 2 rooms / 3 guests; capacity, price consent, role and history isolation, cancellation, logout."
    )


if __name__ == "__main__":
    main()
