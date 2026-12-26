const {app,BrowserWindow,shell}=require('electron');
const path=require('path');
function create(){
 const win=new BrowserWindow({width:1280,height:800,backgroundColor:'#061233',autoHideMenuBar:true,title:'تــــــــابع',webPreferences:{nodeIntegration:false,contextIsolation:true}});
 win.loadFile(path.join(__dirname,'web','index.html'));
 win.webContents.setWindowOpenHandler(({url})=>{shell.openExternal(url);return{action:'deny'};});
}
app.whenReady().then(create);
app.on('window-all-closed',()=>app.quit());
