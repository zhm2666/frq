import {createRouter,createWebHashHistory} from 'vue-router';
import Internal from '../views/Internal/Internal.vue';
import Applications from '../views/Applications/Applications.vue';
import Deploy from '../views/Deploy/Deploy.vue';

const routes = [
    {path: '/',component: Internal,children:[
        {
            path:"/apps",component:Applications
         },
         {
             path:"/deploy",component: Deploy
         },
    ]},
]

const router = createRouter({
    history: createWebHashHistory(),
    routes,
  })
export default router