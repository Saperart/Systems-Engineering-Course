'use strict';
const assert = require('node:assert/strict');
const { randomUUID } = require('node:crypto');
const { readFileSync, mkdirSync, existsSync } = require('node:fs');
const { createServer } = require('node:http');
const path = require('node:path');
const puppeteer = require('puppeteer-core');

const html = path.join(__dirname, '../stay/internal/controller/http/index.html');
const day = (offset, start = new Date()) => {
  const d = new Date(start);
  d.setUTCDate(d.getUTCDate() + offset);
  return d.toISOString().slice(0, 10);
};
const issues = [];
async function tab(browser, url, width) {
  const ctx = await browser.createBrowserContext();
  const pg = await ctx.newPage();
  await pg.setViewport({ width, height: 900 });
  pg.setDefaultTimeout(7000);
  pg.on('pageerror', (e) => issues.push(e.message));
  // Keep the entire browser inside the selected origin, including redirects.
  await pg.setRequestInterception(true);
  pg.on('request', (r) =>
    new URL(r.url()).origin === new URL(url).origin ? r.continue() : r.abort(),
  );
  await pg.goto(url);
  await pg.waitForSelector('#nav button');
  return pg;
}
async function click(pg, text) {
  const button = await pg.waitForFunction(
    (t) =>
      [...document.querySelectorAll('button')].find(
        (e) => e.textContent.trim() === t && e.getClientRects().length && !e.disabled,
      ),
    {},
    text,
  );
  try {
    await button.asElement().click();
  } finally {
    await button.dispose();
  }
}
async function visible(pg, text) {
  await pg.waitForFunction((t) => document.body.innerText.includes(t), {}, text);
}
async function fits(pg) {
  assert.ok(
    await pg.evaluate(() => document.documentElement.scrollWidth <= innerWidth),
    'page overflows viewport',
  );
}
async function form(pg, id, fields) {
  const f = await pg.waitForSelector(`form#${id}`);
  await f.evaluate((form, values) => {
    for (const [key, val] of Object.entries(values)) {
      const i = form.elements.namedItem(key);
      if (!i) throw Error(`Missing input ${key}`);
      if (i.type === 'checkbox') i.checked = !!val;
      else i.value = String(val);
      i.dispatchEvent(new Event('input', { bubbles: true }));
    }
  }, fields);
  await pg.click(`form#${id} button[type="submit"]`);
}
async function response(pg, urlPath, method, activity) {
  const [r] = await Promise.all([
    pg.waitForResponse(
      (r) => new URL(r.url()).pathname === '/api/' + urlPath && r.request().method() === method,
    ),
    activity(),
  ]);
  return r;
}
async function shot(pg, name) {
  if (!process.env.SHOT_DIR) return;
  mkdirSync(process.env.SHOT_DIR, { recursive: true });
  await pg.screenshot({ path: path.join(process.env.SHOT_DIR, name + '.png') });
}

// Deterministic UI-level deadline race. This server only binds an ephemeral loopback port;
// it has no database, does not contact Stay, and cannot use a deployed account.
async function cancellationFixture(browser, filename) {
  const pageBytes = readFileSync(filename);
  const booking = {
    code: 'K-fixture',
    hotel: 'Тихий двор',
    category: 'Стандарт',
    party: 2,
    room: '204',
    amount_rub: 10400,
    arrival: day(42),
    departure: day(44),
    status: 'confirmed',
  };
  let outcome = 'expired',
    posts = [],
    trace = [],
    release,
    started,
    sessionActive = true;
  const received = new Promise((resolve) => {
    started = resolve;
  });
  const server = createServer(async (req, res) => {
    const answer = (status, obj) => {
      res.writeHead(status, { 'Content-Type': 'application/json' });
      res.end(JSON.stringify(obj));
    };
    if (req.url === '/') {
      res.writeHead(200, { 'Content-Type': 'text/html; charset=utf-8' });
      return res.end(pageBytes);
    }
    trace.push(`${req.method} ${req.url}`);
    if (req.url === '/api/me') return answer(200, { role: 'guest', name: 'Гость проверки' });
    if (req.method === 'GET' && req.url === '/api/history')
      return sessionActive ? answer(200, [booking]) : answer(401, { error: 'Требуется вход' });
    if (req.method === 'POST' && req.url === '/api/cancel') {
      let body = '';
      for await (const chunk of req) body += chunk;
      posts.push(JSON.parse(body));
      if (outcome === 'expired') return answer(403, { error: 'Операция недоступна' });
      if (outcome === 'inconsistent') return answer(200, true);
      if (outcome === 'delayed') {
        started();
        await new Promise((resolve) => {
          release = resolve;
        });
      }
      booking.status = 'cancelled';
      return answer(200, true);
    }
    answer(404, {});
  });
  await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve));
  try {
    const pg = await tab(browser, `http://127.0.0.1:${server.address().port}`, 390);
    await click(pg, 'Мои брони');
    await visible(pg, booking.code);
    const cancelRequests = [];
    pg.on('request', (r) => {
      if (new URL(r.url()).pathname === '/api/cancel') cancelRequests.push(r.method());
    });
    await click(pg, 'Отменить бронь');
    await pg.waitForNetworkIdle({ idleTime: 100 });
    assert.equal(cancelRequests.length, 0, 'opening the cancellation question sent a request');
    await visible(pg, 'Отменить бронь?');
    await fits(pg);
    await click(pg, 'Оставить бронь');
    await visible(pg, 'Подтверждена');
    await pg.waitForNetworkIdle({ idleTime: 100 });
    assert.deepEqual(cancelRequests, [], 'keeping a booking sent a cancellation request');
    await click(pg, 'Отменить бронь');
    let r = await response(pg, 'cancel', 'POST', () => click(pg, 'Да, отменить'));
    assert.equal(r.status(), 403);
    await visible(pg, 'Срок отмены истёк');
    await visible(pg, 'Подтверждена');
    assert.ok(!(await pg.$eval('main', (m) => m.innerText)).includes('Бронь отменена'));
    assert.ok(
      !(await pg.$$eval('button', (bs) => bs.some((b) => b.textContent === 'Отменить бронь'))),
      'expired booking must not still offer cancellation',
    );
    // New visit restores the future-eligible fixture; test the success path independently.
    outcome = 'inconsistent';
    await pg.reload();
    await click(pg, 'Мои брони');
    await click(pg, 'Отменить бронь');
    await response(pg, 'cancel', 'POST', () => click(pg, 'Да, отменить'));
    await visible(pg, 'Отмена не подтверждена');
    await visible(pg, 'Подтверждена');
    assert.ok(!(await pg.$eval('main', (m) => m.innerText)).includes('Бронь отменена'));
    outcome = 'delayed';
    await click(pg, 'Отменить бронь');
    await click(pg, 'Да, отменить');
    await Promise.race([
      received,
      new Promise((_, reject) =>
        setTimeout(() => reject(Error('Confirmation did not reach the fixture')), 7000).unref(),
      ),
    ]);
    try {
      assert.ok(
        await pg.$$eval(
          'button',
          (buttons) => buttons.find((b) => b.textContent === 'Оставить бронь')?.disabled,
        ),
        'keep must not be offered after confirmation has been sent',
      );
      await click(pg, 'Найти номер');
    } finally {
      release();
    }
    await pg.waitForNetworkIdle({ idleTime: 100 });
    await visible(pg, 'Поиск гостиницы');
    assert.ok(!(await pg.$eval('main', (m) => m.innerText)).includes('Бронь отменена'));
    booking.status = 'confirmed';
    outcome = 'success';
    await click(pg, 'Мои брони');
    await click(pg, 'Отменить бронь');
    trace.length = 0;
    r = await response(pg, 'cancel', 'POST', () => click(pg, 'Да, отменить'));
    assert.equal(r.status(), 200);
    await visible(pg, 'Отменена');
    await visible(pg, 'Бронь отменена');
    assert.deepEqual(
      trace.filter((s) => s.includes('/api/')),
      ['POST /api/cancel', 'GET /api/history'],
    );
    assert.deepEqual(posts, Array(4).fill({ code: booking.code }));
    assert.deepEqual(cancelRequests, Array(4).fill('POST'));
    await fits(pg);
    sessionActive = false;
    await click(pg, 'Мои брони');
    await visible(pg, 'Вход для гостя');
    await visible(pg, 'Без входа');
    assert.ok(
      !(await pg.$eval('main', (m) => m.innerText)).includes(booking.code),
      'expired session leaked booking data',
    );
    console.log(
      'PASS fixture: open 0 POST; keep 0 POST; expired 403 and inconsistent 200 do not show success; explicit confirmation 1 POST, then GET history.',
    );
  } finally {
    server.closeAllConnections();
    await new Promise((resolve) => server.close(resolve));
  }
}

// Store the booking before losing its receipt. Only the history endpoint can recover it.
async function bookingReceiptFixture(browser, filename) {
  const pageBytes = readFileSync(filename),
    start = day(42),
    end = day(44);
  const offer = {
    hotel: 7,
    category: 2,
    name: 'Тихий двор',
    label: 'Стандарт',
    arrival: start,
    departure: end,
    amount: 1000000,
  };
  const intent = {
    hotel: 7,
    category: 2,
    arrival: start,
    departure: end,
    party: 2,
    amount: 1000000,
  };
  const code = 'K-0123456789abcdef01234567';
  let outcome, release, failHistory, posts, historyReads, rows;
  const server = createServer(async (req, res) => {
    // A fresh socket isolates app resubmission from Chromium's transport retry on a reused connection.
    res.setHeader('Connection', 'close');
    const route = new URL(req.url, 'http://localhost').pathname;
    const json = (s, obj) => {
      res.writeHead(s, { 'Content-Type': 'application/json' });
      res.end(JSON.stringify(obj));
    };
    if (route === '/') {
      res.writeHead(200, { 'Content-Type': 'text/html; charset=utf-8' });
      return res.end(pageBytes);
    }
    if (route === '/api/me') return json(200, { role: 'guest', name: 'Гость проверки' });
    if (route === '/api/search') return json(200, [offer]);
    if (req.method === 'GET' && route === '/api/history') {
      historyReads++;
      return failHistory ? json(503, { error: 'Сбой сервиса' }) : json(200, rows);
    }
    if (req.method === 'POST' && route === '/api/book') {
      let body = '';
      for await (const chunk of req) body += chunk;
      const request = JSON.parse(body);
      posts.push(request);
      rows.push({
        code,
        hotel: offer.name,
        category: offer.label,
        arrival: request.arrival,
        departure: request.departure,
        party: request.party,
        room: '204',
        amount_rub: request.amount / 100,
        status: 'confirmed',
      });
      if (outcome === 'drop') return res.destroy();
      if (outcome === 'stale') {
        res.writeHead(200, { 'Content-Type': 'application/json' });
        res.write('{"code":');
        release = () => res.destroy();
        return;
      }
      if (outcome === '503') return json(503, { error: 'Сбой сервиса' });
      if (outcome === 'bad-json') {
        res.writeHead(200, { 'Content-Type': 'application/json' });
        return res.end('{');
      }
      if (outcome === 'missing') return json(200, {});
      if (outcome === 'invalid') return json(200, { code: '   ' });
      return json(200, { code, amount: offer.amount });
    }
    json(404, {});
  });
  await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve));
  try {
    for (outcome of ['drop', '503', 'bad-json', 'missing', 'invalid', 'stale', 'success']) {
      posts = [];
      historyReads = 0;
      rows = [];
      failHistory = false;
      const pg = await tab(browser, `http://127.0.0.1:${server.address().port}`, 390);
      const browserPosts = [];
      pg.on('request', (r) => {
        if (r.method() === 'POST' && new URL(r.url()).pathname === '/api/book')
          browserPosts.push(JSON.parse(r.postData()));
      });
      const select = async () => {
        await form(pg, 'search', { city: 'Казань', arrival: start, departure: end, party: 2 });
        await click(pg, 'Выбрать номер');
      };
      const noConfirm = async () =>
        assert.equal(
          await pg.$$eval('button', (bs) =>
            bs.some(
              (b) =>
                b.getClientRects().length &&
                !b.disabled &&
                /Подтвердить бронь|Забронировать за/.test(b.textContent),
            ),
          ),
          false,
          `${outcome}: ambiguous confirmation still offers a booking POST`,
        );
      await select();
      const submit = await pg.waitForSelector('#body .actions button');
      if (outcome === 'stale') {
        // Headers arrived, but the client cannot consume the held JSON body yet.
        await response(pg, 'book', 'POST', () => click(pg, 'Подтвердить бронь'));
        await click(pg, 'Мои брони');
        await visible(pg, code); // A read begun before the POST settled must not unlock submission.
        await click(pg, 'Найти номер');
        release();
      } else await click(pg, 'Подтвердить бронь');
      await pg.waitForFunction((b) => !b.disabled, {}, submit); // The actual click handler settled, even if its button was detached.
      assert.deepEqual(posts, [intent]);
      if (outcome === 'success') {
        await visible(pg, `Бронь подтверждена: ${code}`);
        assert.equal(historyReads, 1);
      } else {
        if (outcome === 'stale') {
          assert.equal(
            await pg.$eval('h1', (e) => e.textContent),
            'Поиск гостиницы',
            'late POST hijacked navigation',
          );
          await select();
        }
        await noConfirm();
        assert.match(await pg.$eval('main', (m) => m.innerText), /Мои брони/i);
        assert.doesNotMatch(
          await pg.$eval('main', (m) => m.innerText),
          /Бронь подтверждена|Бронь не оформлена|попробуйте снова/i,
        );
        const before = historyReads;
        failHistory = true;
        await click(pg, 'Проверить мои брони');
        await visible(pg, 'Не удалось загрузить список броней');
        await noConfirm();
        if (outcome === 'drop') {
          await click(pg, 'Найти номер');
          await select();
          await noConfirm();
          await click(pg, 'Мои брони');
          await visible(pg, 'Не удалось загрузить список броней');
        }
        failHistory = false;
        await click(pg, 'Обновить список');
        await visible(pg, code);
        assert.equal(historyReads, before + (outcome === 'drop' ? 3 : 2));
      }
      assert.equal(await pg.$$eval('article[data-code]', (cards) => cards.length), 1);
      await visible(pg, 'Подтверждена');
      assert.deepEqual(posts, [intent]);
      await click(pg, 'Найти номер');
      await select();
      await visible(pg, 'Подтверждение брони');
      assert.deepEqual(posts, [intent], 'a fresh quote needs fresh consent');
      assert.deepEqual(browserPosts, [intent]);
      await pg.browserContext().close();
    }
    console.log(
      'PASS fixture: committed booking remains one POST after dropped/503/invalid receipts and stale navigation; failed history retries only GET; valid receipt verified.',
    );
  } finally {
    server.closeAllConnections();
    await new Promise((resolve) => server.close(resolve));
  }
}

// A changed quote is not a reservation: the guest may leave without a second POST.
async function priceFixture(browser, filename) {
  const amounts = [],
    start = day(42),
    next = day(43),
    end = day(44);
  const offer = {
    hotel: 7,
    category: 2,
    name: 'Тихий двор',
    label: 'Стандарт',
    arrival: start,
    departure: end,
    amount: 1000000,
  };
  const pageBytes = readFileSync(filename);
  const server = createServer(async (req, res) => {
    const u = new URL(req.url, 'http://localhost');
    const json = (s, obj) => {
      res.writeHead(s, { 'Content-Type': 'application/json' });
      res.end(JSON.stringify(obj));
    };
    if (u.pathname === '/') {
      res.writeHead(200, { 'Content-Type': 'text/html; charset=utf-8' });
      return res.end(pageBytes);
    }
    if (u.pathname === '/api/me') return json(200, { role: 'guest', name: 'Гость проверки' });
    if (u.pathname === '/api/search') {
      return json(200, [
        {
          ...offer,
          nights: [
            { date: start, amount: 480000 },
            { date: next, amount: 520000 },
          ],
        },
      ]);
    }
    if (req.method === 'POST' && u.pathname === '/api/book') {
      let body = '';
      for await (const chunk of req) body += chunk;
      amounts.push(JSON.parse(body).amount);
      if (amounts.length === 3) return json(409, { error: 'Свободных номеров не осталось' });
      if (amounts.length === 4) return json(403, { error: 'Операция недоступна' });
      return json(
        409,
        amounts.length === 1
          ? {
              error: 'Цена изменилась',
              new_amount: 1040000,
              nights: [
                { date: start, amount: 480000 },
                { date: next, amount: 560000 },
              ],
            }
          : { error: 'Цена изменилась', new_amount: 1050000 },
      );
    }
    json(404, {});
  });
  await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve));
  try {
    const pg = await tab(browser, `http://127.0.0.1:${server.address().port}`, 390);
    assert.equal(await pg.$eval('h1', (h) => h.textContent), 'Поиск гостиницы');
    await form(pg, 'search', { city: 'Казань', arrival: start, departure: end, party: 2 });
    await click(pg, 'Выбрать номер');
    await visible(pg, 'Подтверждение брони');
    await checkNights(pg, ['4800', '5200']);
    assert.deepEqual(amounts, []);
    await click(pg, 'Подтвердить бронь');
    await visible(pg, 'Цена изменилась');
    await checkNights(pg, ['4800', '5600']);
    assert.match(
      await pg.$eval('#previous-total', (e) => e.innerText.replace(/\s/g, '')),
      /10000₽/,
    );
    assert.match(await pg.$eval('#quote-total', (e) => e.innerText.replace(/\s/g, '')), /10400₽/);
    await visible(pg, 'Бронь пока не оформлена');
    await fits(pg);
    await shot(pg, 'price-change-mobile');
    await click(pg, 'Вернуться к поиску');
    await visible(pg, 'Поиск гостиницы');
    await pg.waitForNetworkIdle({ idleTime: 100 });
    assert.deepEqual(amounts, [1000000]);
    await form(pg, 'search', { city: 'Казань', arrival: start, departure: end, party: 2 });
    await click(pg, 'Выбрать номер');
    await click(pg, 'Подтвердить бронь');
    await visible(pg, 'Разбивка по ночам недоступна');
    assert.equal(await pg.$$eval('#nightly dd', (rows) => rows.length), 0);
    assert.deepEqual(amounts, [1000000, 1000000]);
    const consent = await pg.$eval('#body .actions button', (b) => b.textContent);
    assert.equal(consent.replace(/\s/g, ''), 'Забронироватьза10500₽');
    await click(pg, consent);
    await visible(pg, 'Свободных номеров не осталось');
    await visible(pg, 'Бронь не оформлена');
    await click(pg, 'Вернуться к поиску');
    assert.deepEqual(amounts, [1000000, 1000000, 1050000]);
    await form(pg, 'search', { city: 'Казань', arrival: start, departure: end, party: 2 });
    await click(pg, 'Выбрать номер');
    await click(pg, 'Подтвердить бронь');
    await visible(pg, 'Операция недоступна');
    assert.deepEqual(amounts, [1000000, 1000000, 1050000, 1000000]);
    console.log(
      'PASS fixture: nightly prices and totals; reprice sends no POST until explicit consent at the revised amount; sold-out 409 returns to search.',
    );
  } finally {
    server.closeAllConnections();
    await new Promise((resolve) => server.close(resolve));
  }
}
async function checkNights(pg, expected) {
  await pg.waitForFunction(
    (prices) => {
      const rows = [...document.querySelectorAll('#nightly dd')];
      return (
        rows.length === prices.length &&
        rows.every((r, i) => r.textContent.replace(/\s/g, '') === prices[i] + '₽')
      );
    },
    {},
    expected,
  );
}

const usage = `Browser tests for Ключи (Node 18+, Chromium). From task6:
  npm ci --prefix scripts
  CHROME_BIN=/path/to/chrome node scripts/browser.cjs --fixture
  BROWSER_ISOLATED=1 APP_URL=http://127.0.0.1:<published-port> REP_EMAIL=<fixture-email> REP_PASSWORD=<fixture-password> CHROME_BIN=/path/to/chrome node scripts/browser.cjs --live
Default: --fixture (in-memory loopback servers, no account or deployment).
--live creates a guest, publishes the fresh representative's hotel, modifies rates and books/cancels a room.
Provision a NEW unpublished empty hotel/account on a disposable LOCAL database before EACH live run. Destroy the stand afterwards.
Optional: SHOT_DIR for screenshots; CHROME_NO_SANDBOX=1 only inside an isolated container that requires it.`;
function isolatedURL() {
  assert.equal(
    process.env.BROWSER_ISOLATED,
    '1',
    'Refusing --live without BROWSER_ISOLATED=1 for a disposable database.',
  );
  for (const k of ['APP_URL', 'REP_EMAIL', 'REP_PASSWORD'])
    assert.ok(process.env[k], `${k} is required for --live`);
  const u = new URL(process.env.APP_URL);
  assert.ok(
    ['http:', 'https:'].includes(u.protocol) &&
      ['127.0.0.1', '[::1]', 'localhost'].includes(u.hostname) &&
      !u.username &&
      !u.password &&
      !u.search &&
      !u.hash &&
      u.pathname === '/',
    'APP_URL must be an explicit loopback service origin (no path or credentials).',
  );
  return u.origin;
}
async function live(browser, url) {
  const stamp = randomUUID().slice(0, 8),
    city = `Город-${stamp}`,
    hotel = `Тихий двор ${stamp}`,
    guest = `Гость ${stamp}`;
  const start = new Date(),
    d = (n) => day(n, start);
  const rep = await tab(browser, url, 1150),
    pg = await tab(browser, url, 390);
  const q = {
    city,
    arrival: d(41),
    departure: d(43),
    party: '2',
    amenities: 'Wi-Fi',
    budget: '',
    flex: false,
  };
  await click(rep, 'Кабинет гостиницы');
  const init = await response(rep, 'inventory', 'GET', () =>
    form(rep, 'auth', { email: process.env.REP_EMAIL, password: process.env.REP_PASSWORD }),
  );
  assert.equal(init.status(), 200);
  const hotels = await init.json();
  assert.equal(hotels.length, 1);
  const h = hotels[0];
  assert.ok(
    h.is_published === false &&
      !h.rooms?.length &&
      !h.categories?.length &&
      !h.rates?.length &&
      !h.amenities?.length,
    'Refusing to edit: test representative must have a NEW unpublished empty hotel.',
  );
  async function mutate(kind, values, verify) {
    const [post, fresh] = await Promise.all([
      response(rep, 'inventory', 'POST', () => form(rep, kind, values)),
      rep.waitForResponse(
        (r) => new URL(r.url()).pathname === '/api/inventory' && r.request().method() === 'GET',
      ),
    ]);
    assert.equal(post.status(), 200, `save ${kind}`);
    assert.equal(fresh.status(), 200);
    const [updated] = await fresh.json();
    assert.ok(verify(updated), `GET inventory did not confirm ${kind}`);
    await visible(rep, 'Изменения сохранены');
  }
  await mutate(
    'hotel',
    {
      name: hotel,
      city,
      address: 'Тестовая улица, 7',
      zone: 'Europe/Moscow',
      amenities: 'Wi-Fi',
      published: true,
    },
    (h) => h.name === hotel && h.is_published && h.amenities.includes('Wi-Fi'),
  );
  await mutate('category', { category: 1, name: 'Стандарт', capacity: 2 }, (h) =>
    h.categories.some((c) => c.category_no === 1 && c.capacity === 2),
  );
  await mutate('room', { category: 1, room: '204' }, (h) =>
    h.rooms.some((r) => r.room_no === '204'),
  );
  const rate = (night, value) =>
    mutate('rate', { category: 1, night, amount: value }, (h) =>
      h.rates.some((r) => r.night === night && Number(r.price_rub) === value),
    );
  await rate(d(42), 4800);
  await rate(d(43), 5200);
  await shot(rep, 'inventory');
  async function search(criteria, encodedBudget, expected, trigger) {
    const r = await response(pg, 'search', 'GET', trigger || (() => form(pg, 'search', criteria)));
    assert.equal(r.status(), 200);
    const params = new URL(r.url()).searchParams;
    assert.deepEqual(params.getAll('budget'), encodedBudget);
    assert.deepEqual(params.getAll('amenity'), ['Wi-Fi']);
    for (const k of ['city', 'arrival', 'departure', 'party'])
      assert.equal(params.get(k), String(criteria[k]));
    assert.equal(params.get('flex') === '1', criteria.flex);
    const offers = await r.json();
    assert.equal(offers.length, expected ? 1 : 0);
    if (expected) {
      assert.equal(offers[0].amount, expected);
      assert.equal(offers[0].arrival, d(42));
      assert.equal(offers[0].departure, d(44));
      await visible(pg, 'Выбрать номер');
      await visible(pg, hotel);
    } else await visible(pg, 'Подходящих номеров нет');
    await fits(pg);
  }
  await search(q, [], 0);
  await search({ ...q, flex: true }, [], 1000000, () => click(pg, 'Проверить соседние даты'));
  for (const [budget, encoded, expected] of [
    ['', [], 1000000],
    ['0', ['0'], 0],
    ['9999', ['999900'], 0],
    ['10000', ['1000000'], 1000000],
  ])
    await search({ ...q, budget, flex: true }, encoded, expected);
  console.log(
    'PASS live: exact → adjacent dates; budget omitted / zero / below / equal; browser and Stay agree.',
  );
  const bookPosts = [],
    bookingKeys = [],
    cancelPosts = [];
  pg.on('request', (r) => {
    const p = new URL(r.url()).pathname;
    if (r.method() === 'POST' && p === '/api/book') {
      bookPosts.push(JSON.parse(r.postData()));
      bookingKeys.push(r.headers()['idempotency-key']);
    }
    if (r.method() === 'POST' && p === '/api/cancel') cancelPosts.push(JSON.parse(r.postData()));
  });
  await click(pg, 'Выбрать номер');
  await click(pg, 'Регистрация');
  const reg = await response(pg, 'register', 'POST', () =>
    form(pg, 'auth', { name: guest, email: `guest-${stamp}@example.test`, password: randomUUID() }),
  );
  assert.equal(reg.status(), 200);
  assert.equal((await reg.json()).role, 'guest');
  await visible(pg, 'Подтверждение брони');
  await checkNights(pg, ['4800', '5200']);
  assert.deepEqual(bookPosts, []);
  await rate(d(43), 5600);
  const changed = await response(pg, 'book', 'POST', () => click(pg, 'Подтвердить бронь'));
  assert.equal(changed.status(), 409);
  const revised = await changed.json();
  assert.equal(revised.new_amount, 1040000);
  assert.ok(!revised.code);
  await visible(pg, 'Бронь пока не оформлена');
  assert.match(await pg.$eval('#previous-total', (e) => e.innerText.replace(/\s/g, '')), /10000₽/);
  assert.match(await pg.$eval('#quote-total', (e) => e.innerText.replace(/\s/g, '')), /10400₽/);
  if (revised.nights?.length) await checkNights(pg, ['4800', '5600']);
  else await visible(pg, 'Разбивка по ночам недоступна');
  await shot(pg, 'price-change');
  async function calendar() {
    const r = await response(rep, 'calendar', 'GET', () => click(rep, 'Календарь'));
    assert.equal(r.status(), 200);
    return r.json();
  }
  assert.equal((await calendar()).length, 0, 'repricing must not reserve anything');
  assert.equal(bookPosts.length, 1);
  const confirm = await response(pg, 'book', 'POST', async () => {
    const yes = await pg.$eval('#body .actions button', (e) => e.textContent);
    assert.match(yes.replace(/\s/g, ''), /^Забронироватьза10400₽$/);
    await click(pg, yes);
  });
  assert.equal(confirm.status(), 200);
  const { code, amount } = await confirm.json();
  assert.match(code, /^K-/);
  assert.equal(amount, 1040000);
  assert.deepEqual(
    bookPosts.map((b) => b.amount),
    [1000000, 1040000],
  );
  assert.ok(bookPosts.every((b) => b.arrival === d(42) && b.departure === d(44) && b.party === 2));
  assert.ok(bookingKeys.every((k) => typeof k === 'string' && /^[a-f0-9]{32}$/.test(k)));
  assert.equal(new Set(bookingKeys).size, 2);
  await visible(pg, `Бронь подтверждена: ${code}`);
  await visible(pg, 'Подтверждена');
  let row = (await calendar()).find((b) => b.code === code);
  assert.ok(
    row &&
      row.guest === guest &&
      row.room === '204' &&
      row.status === 'confirmed' &&
      Number(row.amount_rub) === 10400,
  );
  await visible(rep, code);
  await shot(rep, 'calendar');
  await shot(pg, 'guest');
  await click(pg, 'Отменить бронь');
  await visible(pg, 'Отменить бронь?');
  await fits(pg);
  await click(pg, 'Оставить бронь');
  await visible(pg, 'Подтверждена');
  assert.deepEqual(cancelPosts, []);
  row = (await calendar()).find((b) => b.code === code);
  assert.equal(row.status, 'confirmed');
  await click(pg, 'Отменить бронь');
  await shot(pg, 'cancel-question');
  const cancelled = await response(pg, 'cancel', 'POST', () => click(pg, 'Да, отменить'));
  assert.equal(cancelled.status(), 200);
  assert.equal(await cancelled.json(), true);
  await visible(pg, 'Бронь отменена');
  await visible(pg, 'Отменена');
  assert.deepEqual(cancelPosts, [{ code }]);
  row = (await calendar()).find((b) => b.code === code);
  assert.equal(row.status, 'cancelled');
  assert.equal(Number(row.amount_rub), 10400);
  await visible(rep, 'Отменена');
  await click(pg, 'Найти номер');
  await search({ ...q, arrival: d(42), departure: d(44), budget: '', flex: false }, [], 1040000);
  const logout = await response(pg, 'logout', 'POST', () => click(pg, 'Выйти'));
  assert.equal(logout.status(), 200);
  await visible(pg, 'Без входа');
  await pg.reload();
  await visible(pg, 'Без входа');
  console.log(
    'PASS live: guest registration, displayed rates, price consent, history & calendar, cancellation, availability restored, logout; zero page errors.',
  );
}
async function main() {
  const mode = process.argv[2] || '--fixture';
  if (mode === '--help' || mode === '-h') {
    console.log(usage);
    return;
  }
  assert.ok(['--fixture', '--live'].includes(mode), usage);
  const liveURL = mode === '--live' && isolatedURL();
  const executablePath =
    process.env.CHROME_BIN || ['/usr/bin/chromium', '/usr/bin/google-chrome'].find(existsSync);
  assert.ok(executablePath, 'Set CHROME_BIN to a Chromium/Chrome executable.');
  const args = ['--disable-dev-shm-usage'];
  if (process.env.CHROME_NO_SANDBOX === '1') args.push('--no-sandbox');
  const browser = await puppeteer.launch({ executablePath, headless: true, args });
  try {
    if (mode === '--live') await live(browser, liveURL);
    else {
      await cancellationFixture(browser, process.argv[3] || html);
      await priceFixture(browser, process.argv[3] || html);
      await bookingReceiptFixture(browser, process.argv[3] || html);
    }
    assert.deepEqual(issues, []);
  } finally {
    await browser.close();
  }
}
main().catch((e) => {
  console.error(e.message);
  process.exitCode = 1;
});
