(function () {
  var header = document.querySelector("header");
  var lastY = window.scrollY;

  window.addEventListener("scroll", function () {
    var y = window.scrollY;
    if (y > lastY && y > 60) {
      header.classList.add("hidden");
    } else {
      header.classList.remove("hidden");
    }
    lastY = y;
  });
})();
