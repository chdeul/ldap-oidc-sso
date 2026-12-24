// Au démarrage de la page : init
function init() {

    // Query param
    const params = new URLSearchParams(window.location.search)
    const msg  = params.get("msg")
    if ( msg ) {
        // Message en rouge
        let err = document.getElementById("msg-erreur")
        err.innerHTML = msg
    }
    const plru  = params.get("post_logout_redirect_uri")
    if ( plru ) {
         let pl = document.getElementById("postlogout")
         if ( pl ) {
            pl.href = plru
         }
         pl = document.getElementById("redirect")
         if ( pl ) {
            pl.value = plru
         }
    }
    // 
    // document.getElementById("formulaire").requestSubmit();
 }

 function valider() {

    // *** DO the frontlogout  ***
    fetch( "./auth/logout" )
    .then(response => response.json())
    .then(data => {
        // et récupère les clients frontlogout 
        if ( data ) {
            // Appelle "front Logout" des clients enregistrés du SSO 
            for (const [clientid, frontlogout] of Object.entries(data))  {
                if ( frontlogout ) {
                    fetch(frontlogout)
                    // sans gérer les erreurs  
                }
            }
        }
    })
    .catch(error => {
       console.error("Request failed:", error);
       if ( !msg ) {
          // Message en rouge
          let err = document.getElementById("msg-erreur")
          err.innerHTML = "Logout incomplet"
        }
    })
    // Envoi le POST avec formdata : supprime la session globale
    // Et redirige vers index.html ou plru 
    return true
 }