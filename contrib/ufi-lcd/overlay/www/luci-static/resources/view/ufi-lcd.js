'use strict';
'require view';
'require form';

return view.extend({
	render: function() {
		var m, s, o;
		m = new form.Map('ufi-lcd', 'Экран UFI',
			'Короткое нажатие кнопки питания листает экраны, удержание 3 секунды выключает роутер (на зарядке — перезагружает).');
		s = m.section(form.NamedSection, 'main', 'lcd');
		s.anonymous = true;

		o = s.option(form.Flag, 'enabled', 'Включить', 'Если выключить, вернётся штатный экран прошивки.');
		o.default = '1';
		o.rmempty = false;

		o = s.option(form.Value, 'sleep', 'Гасить через, секунд', '0 — не гасить.');
		o.datatype = 'range(0,3600)';
		o.placeholder = '15';

		o = s.option(form.Value, 'brightness', 'Яркость (1–8)');
		o.datatype = 'range(1,8)';
		o.placeholder = '8';

		o = s.option(form.MultiValue, 'pages', 'Какие экраны показывать',
			'Экран «QR-код Wi-Fi» показывает пароль сети любому, кто видит дисплей.');
		o.value('clock', 'Часы и состояние');
		o.value('network', 'Мобильная сеть');
		o.value('phone', 'Телефон: VoLTE и SMS');
		o.value('address', 'Адреса и батарея');
		o.value('system', 'Система');
		o.value('wifi', 'QR-код Wi-Fi');
		o.value('air', 'Качество воздуха');
		o.value('cell', 'Вышка');
		o.value('signal', 'Сигнал LTE');

		o = s.option(form.Value, 'city', 'Город (латиницей)', 'Подпись на экране качества воздуха.');
		o = s.option(form.Value, 'latitude', 'Широта');
		o.datatype = 'and(float,range(-90,90))';
		o = s.option(form.Value, 'longitude', 'Долгота');
		o.datatype = 'and(float,range(-180,180))';
		return m.render();
	}
});
