// Reading progress bar at the top of post pages.
(function () {
  var bar = document.getElementById("read-progress");
  var content = document.querySelector(".page__content");
  if (!bar || !content) return;
  function update() {
    var rect = content.getBoundingClientRect();
    var total = content.offsetHeight - window.innerHeight;
    var done = Math.min(Math.max(-rect.top / (total > 0 ? total : 1), 0), 1);
    bar.style.width = (done * 100) + "%";
  }
  window.addEventListener("scroll", update, { passive: true });
  window.addEventListener("resize", update);
  update();
})();
