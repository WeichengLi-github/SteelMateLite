import { createApp } from 'vue'
import { createPinia } from 'pinia'
import router from './router'
import App from './App.vue'

// Vant组件按需引入（移动端）
import {
    Button, NavBar, Tabbar, TabbarItem, Card, Cell, CellGroup,
    Form, Field, Picker, Popup, Toast, Dialog, Loading, Icon,
    Grid, GridItem, Image as VanImage, Uploader, List, PullRefresh,
    RadioGroup, Radio, Switch
} from 'vant'
import 'vant/lib/index.css'

// Element Plus（PC端）
import ElementPlus from 'element-plus'
import 'element-plus/dist/index.css'
import zhCn from 'element-plus/dist/locale/zh-cn.mjs'

const app = createApp(App)

// 使用Element Plus
app.use(ElementPlus, { locale: zhCn })

// 使用Vant组件
app.use(Button)
app.use(NavBar)
app.use(Tabbar)
app.use(TabbarItem)
app.use(Card)
app.use(Cell)
app.use(CellGroup)
app.use(Form)
app.use(Field)
app.use(Picker)
app.use(Popup)
app.use(Toast)
app.use(Dialog)
app.use(Loading)
app.use(Icon)
app.use(Grid)
app.use(GridItem)
app.use(VanImage)
app.use(Uploader)
app.use(List)
app.use(PullRefresh)
app.use(RadioGroup)
app.use(Radio)
app.use(Switch)

app.use(createPinia())
app.use(router)

app.mount('#app')
