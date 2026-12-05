(function () {
  var panes = Array.prototype.slice.call(document.querySelectorAll("[data-pane]"));
  var toggle = document.getElementById("sync-scroll");
  if (panes.length !== 2 || !toggle) return;

  var lock = false;
  var stored = null;
  try {
    stored = sessionStorage.getItem("compare-sync");
  } catch (err) {
    stored = null;
  }
  if (stored === "0") toggle.checked = false;

  function clamp(n, min, max) {
    return Math.max(min, Math.min(max, n));
  }

  function syncEnabled() {
    return toggle.checked;
  }

  function blocks(pane) {
    return Array.prototype.slice.call(pane.querySelectorAll("[data-key]"));
  }

  function offsetTop(pane, el) {
    return el.getBoundingClientRect().top - pane.getBoundingClientRect().top + pane.scrollTop;
  }

  function findBlock(pane, key) {
    var list = blocks(pane);
    for (var i = 0; i < list.length; i++) {
      if (list[i].getAttribute("data-key") === key) return list[i];
    }
    return null;
  }

  function roomOf(pane, el) {
    return el.offsetHeight - pane.clientHeight;
  }

  function measure(pane) {
    var list = blocks(pane);
    var current = list[0];
    var currentTop = 0;
    var y = pane.scrollTop;
    for (var i = 0; i < list.length; i++) {
      var top = offsetTop(pane, list[i]);
      if (top <= y + 2) {
        current = list[i];
        currentTop = top;
      } else {
        break;
      }
    }
    var room = roomOf(pane, current);
    var progress = room > 1 ? clamp((y - currentTop) / room, 0, 1) : 0;
    return {
      key: current.getAttribute("data-key"),
      progress: progress,
      room: room
    };
  }

  function apply(pane, key, progress) {
    var el = findBlock(pane, key);
    if (!el) return;
    var top = offsetTop(pane, el);
    var room = roomOf(pane, el);
    pane.scrollTop = room > 1 ? top + progress * room : top;
  }

  function mark(key) {
    panes.forEach(function (pane) {
      blocks(pane).forEach(function (el) {
        el.classList.toggle("is-current", el.getAttribute("data-key") === key);
      });
    });
  }

  function otherPane(source) {
    return panes[0] === source ? panes[1] : panes[0];
  }

  // 短い側のわずかなスクロールで、長い側の読み進め位置を先頭に戻さない。
  function syncFrom(source) {
    if (lock || !syncEnabled()) return;
    var measured = measure(source);
    var other = otherPane(source);
    var otherMeasured = measure(other);
    mark(measured.key);
    if (measured.room <= 1 && otherMeasured.key === measured.key && otherMeasured.progress > 0) {
      return;
    }
    lock = true;
    apply(other, measured.key, measured.progress);
    lock = false;
  }

  panes.forEach(function (pane) {
    pane.addEventListener("scroll", function () {
      syncFrom(pane);
    }, { passive: true });

    // 未訳のように節が画面より短い側でも、ホイールで長い側の同じ節を読み進められる。
    pane.addEventListener("wheel", function (event) {
      if (!syncEnabled() || event.deltaY === 0) return;
      var measured = measure(pane);
      var other = otherPane(pane);
      var mine = findBlock(pane, measured.key);
      var theirs = findBlock(other, measured.key);
      if (!mine || !theirs) return;
      var theirRoom = roomOf(other, theirs);
      if (measured.room > 1 || theirRoom <= 1) return;
      var otherMeasured = measure(other);
      var delta = event.deltaMode === 1 ? event.deltaY * 16 : event.deltaY;
      var next = clamp(otherMeasured.progress + delta / theirRoom, 0, 1);
      var atEnd = delta > 0 && otherMeasured.progress >= 1;
      var atStart = delta < 0 && otherMeasured.progress <= 0;
      if (atEnd || atStart) return;
      event.preventDefault();
      lock = true;
      apply(other, measured.key, next);
      apply(pane, measured.key, next);
      mark(measured.key);
      lock = false;
    }, { passive: false });
  });

  toggle.addEventListener("change", function () {
    try {
      sessionStorage.setItem("compare-sync", toggle.checked ? "1" : "0");
    } catch (err) {
      /* 保存できなくても同期自体は動く。 */
    }
    if (toggle.checked) syncFrom(panes[0]);
  });

  mark(measure(panes[0]).key);
})();
