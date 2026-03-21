document.addEventListener('DOMContentLoaded', function() {
    const changeColorBtn = document.getElementById('changeColorBtn');
    const apiTestBtn = document.getElementById('apiTestBtn');
    const hostTimeBtn = document.getElementById('hostTimeBtn');
    const timeUpdateBtn = document.getElementById('timeUpdateBtn');
    const apiResult = document.getElementById('apiResult');
    const background = document.querySelector('.background');
    const timeElement = document.querySelector('.detail-item:nth-child(1) strong');

    const backgrounds = [
        'linear-gradient(135deg, #667eea 0%, #764ba2 100%)',
        'linear-gradient(135deg, #f093fb 0%, #f5576c 100%)',
        'linear-gradient(135deg, #4facfe 0%, #00f2fe 100%)',
        'linear-gradient(135deg, #43e97b 0%, #38f9d7 100%)',
        'linear-gradient(135deg, #fa709a 0%, #fee140 100%)',
        'linear-gradient(135deg, #a8edea 0%, #fed6e3 100%)',
        'linear-gradient(135deg, #d299c2 0%, #fef9d7 100%)',
        'linear-gradient(135deg, #89f7fe 0%, #66a6ff 100%)'
    ];

    let currentBgIndex = 0;

    function endpoint(path) {
        return new URL(path, document.baseURI).toString();
    }

    function showResult(payload) {
        apiResult.textContent = typeof payload === 'string' ? payload : JSON.stringify(payload, null, 2);
        apiResult.style.display = 'block';
    }

    function withBusy(button, text) {
        const original = button.innerHTML;
        button.innerHTML = text;
        button.disabled = true;
        return function restore() {
            button.innerHTML = original;
            button.disabled = false;
        };
    }

    changeColorBtn.addEventListener('click', function() {
        currentBgIndex = (currentBgIndex + 1) % backgrounds.length;
        background.style.background = backgrounds[currentBgIndex];
        background.style.opacity = '0.8';
        setTimeout(() => {
            background.style.opacity = '1';
        }, 300);
    });

    apiTestBtn.addEventListener('click', function() {
        const restore = withBusy(apiTestBtn, '<i class="fas fa-spinner fa-spin"></i> 请求中...');
        fetch(endpoint('api/hello'))
            .then(response => response.json())
            .then(data => showResult(data))
            .catch(error => showResult('API请求错误: ' + error))
            .finally(restore);
    });

    hostTimeBtn.addEventListener('click', function() {
        const restore = withBusy(hostTimeBtn, '<i class="fas fa-spinner fa-spin"></i> 请求中...');
        fetch(endpoint('api/host-time'))
            .then(response => response.json())
            .then(data => showResult(data))
            .catch(error => showResult('HostExec请求错误: ' + error))
            .finally(restore);
    });

    timeUpdateBtn.addEventListener('click', function() {
        const now = new Date();
        const formattedTime = now.getFullYear() + '-' +
            String(now.getMonth() + 1).padStart(2, '0') + '-' +
            String(now.getDate()).padStart(2, '0') + ' ' +
            String(now.getHours()).padStart(2, '0') + ':' +
            String(now.getMinutes()).padStart(2, '0') + ':' +
            String(now.getSeconds()).padStart(2, '0');

        timeElement.textContent = formattedTime;
        timeUpdateBtn.innerHTML = '<i class="fas fa-check"></i> 已更新';
        setTimeout(() => {
            timeUpdateBtn.innerHTML = '<i class="fas fa-redo"></i> 更新时间';
        }, 1000);
    });

    const now = new Date();
    const formattedTime = now.getFullYear() + '-' +
        String(now.getMonth() + 1).padStart(2, '0') + '-' +
        String(now.getDate()).padStart(2, '0') + ' ' +
        String(now.getHours()).padStart(2, '0') + ':' +
        String(now.getMinutes()).padStart(2, '0') + ':' +
        String(now.getSeconds()).padStart(2, '0');
    timeElement.textContent = formattedTime;
});
