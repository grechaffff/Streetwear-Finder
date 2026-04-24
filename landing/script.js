// Burger
const burger = document.getElementById('burger');
const navMob = document.getElementById('navMob');
if (burger && navMob) {
  burger.addEventListener('click', () => navMob.classList.toggle('open'));
  navMob.querySelectorAll('a').forEach(a => a.addEventListener('click', () => navMob.classList.remove('open')));
}

// Smooth scroll
document.querySelectorAll('a[href^="#"]').forEach(a => {
  a.addEventListener('click', e => {
    const t = document.querySelector(a.getAttribute('href'));
    if (t) { e.preventDefault(); t.scrollIntoView({ behavior: 'smooth', block: 'start' }); }
  });
});

// FAQ accordion — close others
document.querySelectorAll('.faq-item').forEach(el => {
  el.addEventListener('toggle', () => {
    if (el.open) document.querySelectorAll('.faq-item[open]').forEach(o => { if (o !== el) o.removeAttribute('open'); });
  });
});

// Fade-in
const io = new IntersectionObserver(entries => {
  entries.forEach(e => {
    if (e.isIntersecting) { e.target.classList.add('vis'); io.unobserve(e.target); }
  });
}, { threshold: 0.08 });

document.querySelectorAll('.step, .feat, .faq-item, .bcard').forEach((el, i) => {
  el.style.setProperty('--i', i);
  el.classList.add('anim');
  io.observe(el);
});
