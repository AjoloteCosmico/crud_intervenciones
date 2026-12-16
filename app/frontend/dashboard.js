'use strict';
const $ = (selector, root = document) => root.querySelector(selector);
let initialized = false;
let currentUser = null;
const chartData = [['Pintura',410],['Escultura',220],['Cerámica',305],['Textil',140],['Fotografía',130],['Documento',79]];

export function setDashboardUser(user) { currentUser = user; }

function setTheme(theme) {
  document.documentElement.dataset.theme = theme;
  const dark = theme === 'dark';
  $('#themeIcon').className = dark ? 'fa-solid fa-sun' : 'fa-solid fa-moon';
  $('#themeLabel').textContent = dark ? 'Modo claro' : 'Modo oscuro';
  $('#themeBtn').setAttribute('aria-label', dark ? 'Cambiar a modo claro' : 'Cambiar a modo oscuro');
  try { localStorage.setItem('collections-theme', theme); } catch (_) {}
}
function initTheme() {
  let saved = null;
  try { saved = localStorage.getItem('collections-theme'); } catch (_) {}
  const preferred = window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
  setTheme(saved || preferred);
  $('#themeBtn').addEventListener('click', () => setTheme(document.documentElement.dataset.theme === 'dark' ? 'light' : 'dark'));
}
function renderChart() {
  const host = $('#chart');
  if (!host) return;
  const width=640,height=250,pad={left:42,right:12,top:20,bottom:48},max=500;
  const plotHeight=height-pad.top-pad.bottom,band=(width-pad.left-pad.right)/chartData.length;
  let svg='<svg viewBox="0 0 '+width+' '+height+'" xmlns="http://www.w3.org/2000/svg" aria-hidden="true">';
  for(let i=0;i<=4;i++){
    const y=pad.top+plotHeight*i/4,value=max*(1-i/4);
    svg+='<line class="grid" x1="'+pad.left+'" x2="'+(width-pad.right)+'" y1="'+y+'" y2="'+y+'"/>';
    svg+='<text x="'+(pad.left-8)+'" y="'+(y+4)+'" text-anchor="end">'+value+'</text>';
  }
  chartData.forEach(([label,value],index)=>{
    const barWidth=band*.58,barHeight=plotHeight*value/max;
    const x=pad.left+band*index+(band-barWidth)/2,y=pad.top+plotHeight-barHeight,center=x+barWidth/2;
    svg+='<rect class="bar" x="'+x+'" y="'+y+'" width="'+barWidth+'" height="'+barHeight+'" rx="5"/>';
    svg+='<text class="val" x="'+center+'" y="'+(y-7)+'" text-anchor="middle">'+value+'</text>';
    svg+='<text x="'+center+'" y="'+(height-17)+'" text-anchor="middle">'+label+'</text>';
  });
  host.innerHTML=svg+'</svg>';
}
function showToast(message) {
  const toast=$('#toast');toast.textContent=message;toast.classList.add('on');
  window.clearTimeout(showToast.timeout);
  showToast.timeout=window.setTimeout(()=>toast.classList.remove('on'),2800);
}
export function initDashboard(onLogout) {
  if(initialized)return;
  initialized=true;
  initTheme();
  renderChart();
  $('#today').textContent=new Date().toLocaleDateString('es-MX',{weekday:'long',day:'numeric',month:'long',year:'numeric'});
  document.addEventListener('click',(event)=>{
    const coming=event.target.closest('[data-coming]');
    if(coming)showToast(coming.dataset.coming+': lo integraremos en la siguiente etapa.');
  });
}
