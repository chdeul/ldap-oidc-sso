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
    // Formulaire caché : validé automatiquement 
    document.getElementById("formulaire").requestSubmit();
 }

 // Do Global logout : on all sso clients, call their frontlogout url
 // and close sso global session 
 async function valider() {

    // *** DO the frontlogout  ***
 
    // Get logout-urls of all sso clients
    const response = await fetch("/oidc/ui/auth/logout",{signal: AbortSignal.timeout(2000)});
    if (!response.ok) {
       if ( !msg ) {
          // Message en rouge
          let err = document.getElementById("msg-erreur")
          err.innerHTML = "Logout incomplet"
        }
       throw new Error(`Logout URLs: HTTP ${response.status}`);
    }
    // Call these urls,  wait all returns
    const data = await response.json();
    const results = await Promise.allSettled(
        Object.entries(data ?? {})
        .filter(([, url]) => url)
        .map(async ([clientid, url]) => {
            // Same origin (proxy) fetch : Cookies gérés
            const response = await fetch(url,{signal: AbortSignal.timeout(2000),redirect:"manual",cache: "no-store"})
            //console.log(clientid, "logout:", response.status)
        })
    )
    // Log results ( timeout, ... )
    for (const result of results) {
        if (result.status === "rejected") {
            console.error("Front logout failed:", result.reason);
        }
    }
    // console.log("sso-ui logout : POST")

    // true : Envoi le POST avec formdata : supprime la session globale
    // Et redirige vers index.html ou post logout request url 
    return true
 }