var apiAdresi = 'http://localhost:8080/api/v1/todos';
var authAdresi = 'http://localhost:8080/api/v1/auth';

function tokenAl() {
    return localStorage.getItem('jwt_token');
}

function tokenKaydet(token) {
    localStorage.setItem('jwt_token', token);
}

function oturumuKapat() {
    localStorage.removeItem('jwt_token');
    alert('Oturum kapatildi.');
    ekranKontrol();
}

function ekranKontrol() {
    var token = tokenAl();
    var authKart = document.getElementById('auth-section');
    var todoKart = document.getElementById('todo-section');

    if (token) {
        if (authKart) authKart.style.display = 'none';
        if (todoKart) todoKart.style.display = 'block';
        tabloyuDoldur();
    } else {
        if (authKart) authKart.style.display = 'block';
        if (todoKart) todoKart.style.display = 'none';
    }
}

async function registerYap(kullaniciAdi, sifre) {
    var cevap = await fetch(authAdresi + '/register', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json'
        },
        body: JSON.stringify({ username: kullaniciAdi, password: sifre })
    });

    if (!cevap.ok) {
        var hata = await cevap.json();
        alert('Kayit hatasi: ' + (hata.error || 'Kayit basarisiz'));
        return false;
    }

    alert('Kayit basarili! Simdi giris yapabilirsiniz.');
    return true;
}

async function loginYap(kullaniciAdi, sifre) {
    var cevap = await fetch(authAdresi + '/login', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json'
        },
        body: JSON.stringify({ username: kullaniciAdi, password: sifre })
    });

    if (!cevap.ok) {
        alert('Kullanici adi veya sifre hatali!');
        return false;
    }

    var veri = await cevap.json();
    tokenKaydet(veri.token);
    ekranKontrol();
    return true;
}

async function tabloyuDoldur(aramaMetni) {
    if (aramaMetni === undefined) {
        aramaMetni = '';
    }

    var token = tokenAl();
    if (!token) {
        return;
    }

    var tabloGovde = document.getElementById('todo-body');
    if (!tabloGovde) return;
    tabloGovde.innerHTML = '';

    var cevap = await fetch(apiAdresi, {
        method: 'GET',
        headers: {
            'Authorization': 'Bearer ' + token
        }
    });

    if (!cevap.ok) {
        if (cevap.status === 401) {
            localStorage.removeItem('jwt_token');
            ekranKontrol();
        }
        return;
    }

    var gorevler = await cevap.json();

    gorevler.sort(function(a, b) {
        if (a.completed && !b.completed) return 1;
        if (!a.completed && b.completed) return -1;
        return 0;
    });

    if (aramaMetni) {
        gorevler = gorevler.filter(function(g) {
            return g.title.toLowerCase().includes(aramaMetni.toLowerCase());
        });
    }

    gorevler.forEach(function(gorev) {
        var satir = document.createElement('tr');

        var sutunAd = document.createElement('td');
        sutunAd.classList.add('todo-name');

        var kutu = document.createElement('input');
        kutu.type = 'checkbox';
        kutu.classList.add('check-box');

        if (gorev.completed) {
            kutu.checked = true;
            satir.style.textDecoration = 'line-through';
            satir.style.opacity = '0.6';
        } else {
            kutu.checked = false;
        }

        kutu.onchange = async function() {
            var guncelVeri = {
                title: gorev.title,
                completed: !gorev.completed
            };

            await fetch(apiAdresi + '/' + gorev.id, {
                method: 'PUT',
                headers: {
                    'Content-Type': 'application/json',
                    'Authorization': 'Bearer ' + tokenAl()
                },
                body: JSON.stringify(guncelVeri)
            });

            tabloyuDoldur(document.getElementById('bar').value.trim());
        };

        var yazi = document.createTextNode(gorev.title);
        
        sutunAd.appendChild(kutu);
        sutunAd.appendChild(yazi);

        var sutunButonlar = document.createElement('td');
        sutunButonlar.classList.add('actions-cell');
        
        var duzenleButon = document.createElement('button');
        duzenleButon.textContent = 'Düzenle';
        duzenleButon.classList.add('btn-edit');
        duzenleButon.onclick = function() {
            gorevDuzenle(gorev.id, gorev.title, gorev.completed);
        };

        var silButon = document.createElement('button');
        silButon.textContent = 'Sil';
        silButon.classList.add('btn-delete');
        silButon.onclick = function() {
            gorevSil(gorev.id);
        };
        
        sutunButonlar.appendChild(duzenleButon);
        sutunButonlar.appendChild(silButon);
        
        satir.appendChild(sutunAd);
        satir.appendChild(sutunButonlar);
        
        tabloGovde.appendChild(satir);
    });
}

async function addTodo() {
    var inputKutusu = document.getElementById('bar');
    var metin = inputKutusu.value.trim();
    
    if (metin === '') {
        alert('Lütfen bir görev girin.');
        return;
    }

    var token = tokenAl();
    if (!token) {
        alert('Lütfen önce giris yapin.');
        return;
    }

    var yeniGorev = {
        title: metin,
        completed: false
    };

    await fetch(apiAdresi, {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
            'Authorization': 'Bearer ' + token
        },
        body: JSON.stringify(yeniGorev)
    });
    
    inputKutusu.value = '';
    tabloyuDoldur();
}

async function gorevSil(id) {
    var token = tokenAl();
    if (!token) return;

    await fetch(apiAdresi + '/' + id, {
        method: 'DELETE',
        headers: {
            'Authorization': 'Bearer ' + token
        }
    });
    tabloyuDoldur(document.getElementById('bar').value.trim());
}

async function gorevDuzenle(id, eskiBaslik, durum) {
    var token = tokenAl();
    if (!token) return;

    var yeniBaslik = prompt('Görevi düzenleyin:', eskiBaslik);
    if (yeniBaslik !== null && yeniBaslik.trim() !== '') {
        var guncellenmisGorev = {
            title: yeniBaslik.trim(),
            completed: durum
        };

        await fetch(apiAdresi + '/' + id, {
            method: 'PUT',
            headers: {
                'Content-Type': 'application/json',
                'Authorization': 'Bearer ' + token
            },
            body: JSON.stringify(guncellenmisGorev)
        });

        tabloyuDoldur(document.getElementById('bar').value.trim());
    }
}

var aramaButon = document.getElementById('search-button');
if (aramaButon) {
    aramaButon.onclick = function() {
        var aramaMetni = document.getElementById('bar').value.trim();
        tabloyuDoldur(aramaMetni);
    };
}

var girdiAlani = document.getElementById('bar');
if (girdiAlani) {
    girdiAlani.onkeyup = function(e) {
        if (e.key === 'Enter') {
            var aramaMetni = this.value.trim();
            tabloyuDoldur(aramaMetni);
        }
    };
}

var loginButon = document.getElementById('login-btn');
if (loginButon) {
    loginButon.onclick = function() {
        var kadi = document.getElementById('auth-username').value.trim();
        var sifre = document.getElementById('auth-password').value;
        if (kadi !== '' && sifre !== '') {
            loginYap(kadi, sifre);
        } else {
            alert('Lütfen alanlari doldurun.');
        }
    };
}

var registerButon = document.getElementById('register-btn');
if (registerButon) {
    registerButon.onclick = function() {
        var kadi = document.getElementById('auth-username').value.trim();
        var sifre = document.getElementById('auth-password').value;
        if (kadi !== '' && sifre !== '') {
            registerYap(kadi, sifre);
        } else {
            alert('Lütfen alanlari doldurun.');
        }
    };
}

ekranKontrol();